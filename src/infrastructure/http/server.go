package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	authenticatevoter "TCC/src/application/authenticate_voter"
	castvote "TCC/src/application/cast_vote"
	createelection "TCC/src/application/create_election"
	registervoter "TCC/src/application/register_voter"
	"TCC/src/domain/election"
	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
	"TCC/src/domain/tally"
	"TCC/src/infrastructure/config"
	cryptoinfra "TCC/src/infrastructure/crypto"
	"TCC/src/infrastructure/security"
)

// Server expõe a API REST v1.
type Server struct {
	app *config.App
}

// NewServer cria o router HTTP.
func NewServer(app *config.App) http.Handler {
	sec := app.HTTPSecurity
	globalLim := newSlidingRPM(sec.RateLimitGlobalRPM, time.Minute)
	authLim := newSlidingRPM(sec.RateLimitLoginRPM, time.Minute)
	s := &Server{app: app}
	r := chi.NewRouter()
	r.Use(SecurityHeaders)
	r.Use(CORS(sec))
	r.Use(IPRateLimit(globalLim, sec))
	r.Get("/health", s.health)
	r.Get("/ready", s.ready)

	r.Route("/v1", func(r chi.Router) {
		r.Post("/voters", s.registerVoter)

		r.Route("/auth", func(r chi.Router) {
			r.Use(IPRateLimit(authLim, sec))
			r.Post("/login", s.login)
			r.Post("/refresh", s.refresh)
			r.Post("/logout", s.logout)
		})

		r.Get("/elections/{electionID}", s.getElection)
		r.Get("/elections/{electionID}/results", s.getResults)
		r.Get("/elections/{electionID}/ledger", s.getLedger)
		r.Get("/ledger/verify", s.verifyLedger)

		r.Group(func(r chi.Router) {
			r.Use(BearerJWT(s.app.JWTSecret, s.app.RevokedJTI))
			r.Get("/me", s.me)
			r.Get("/elections/{electionID}/eligibility", s.eligibility)
			r.Post("/elections/{electionID}/votes", s.castVote)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(BearerJWT(s.app.JWTSecret, s.app.RevokedJTI))
			r.Use(RequireAdmin)
			r.Post("/elections", s.adminCreateElection)
			r.Get("/elections", s.adminListElections)
			r.Get("/elections/{electionID}", s.adminGetElection)
			r.Patch("/elections/{electionID}", s.adminPatchElection)
			r.Post("/elections/{electionID}/open", s.adminOpenElection)
			r.Post("/elections/{electionID}/close", s.adminCloseElection)
		})
	})
	return r
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return ""
	}
	return strings.TrimSpace(h[7:])
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.app.DB.PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalido"})
		return false
	}
	return true
}

// --- public ---

type registerBody struct {
	Name            string `json:"name"`
	InstitutionalID string `json:"institutional_id"`
	Password        string `json:"password"`
}

func (s *Server) registerVoter(w http.ResponseWriter, r *http.Request) {
	var body registerBody
	if !readJSON(w, r, &body) {
		return
	}
	res, err := s.app.Register.Handle(r.Context(), registervoter.Command{
		Name:              body.Name,
		InstitutionalID:   body.InstitutionalID,
		PasswordPlaintext: body.Password,
	})
	if err != nil {
		if errors.Is(err, identity.ErrInstitutionalIDTaken) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "identificador ja cadastrado"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

type loginBody struct {
	InstitutionalID string `json:"institutional_id"`
	Password        string `json:"password"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body loginBody
	if !readJSON(w, r, &body) {
		return
	}
	ip := ClientIP(r, s.app.HTTPSecurity)
	ctx := authenticatevoter.ContextWithClientIP(r.Context(), ip)
	res, err := s.app.Login.Handle(ctx, authenticatevoter.Command{
		InstitutionalID:   body.InstitutionalID,
		PasswordPlaintext: body.Password,
	})
	if err != nil {
		if errors.Is(err, security.ErrAccountLocked) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "conta temporariamente bloqueada"})
			return
		}
		if errors.Is(err, authenticatevoter.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "credenciais invalidas"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ttl := s.app.HTTPSecurity.AccessTokenTTL
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	tok, err := SignAccessToken(s.app.JWTSecret, res.VoterID, res.Role, ttl, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token"})
		return
	}
	out := map[string]any{
		"access_token": tok,
		"token_type":   "Bearer",
		"expires_in":   int(ttl.Seconds()),
	}
	if s.app.RefreshTokens != nil {
		plain, err := cryptoinfra.RandomOpaqueToken()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "refresh"})
			return
		}
		exp := time.Now().UTC().Add(s.app.HTTPSecurity.RefreshTokenTTL)
		if err := s.app.RefreshTokens.Create(ctx, res.VoterID, plain, exp); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "refresh persistencia"})
			return
		}
		out["refresh_token"] = plain
	}
	writeJSON(w, http.StatusOK, out)
}

type refreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	var body refreshBody
	if !readJSON(w, r, &body) || body.RefreshToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "refresh_token obrigatorio"})
		return
	}
	if s.app.RefreshTokens == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "refresh nao configurado"})
		return
	}
	newExp := time.Now().UTC().Add(s.app.HTTPSecurity.RefreshTokenTTL)
	vid, newRefresh, err := s.app.RefreshTokens.ValidateAndRotate(r.Context(), body.RefreshToken, newExp)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "refresh invalido"})
		return
	}
	v, err := s.app.Voters.GetByID(r.Context(), shared.VoterID(vid))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "usuario"})
		return
	}
	ttl := s.app.HTTPSecurity.AccessTokenTTL
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	tok, err := SignAccessToken(s.app.JWTSecret, string(v.ID), v.Role, ttl, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  tok,
		"token_type":    "Bearer",
		"expires_in":    int(ttl.Seconds()),
		"refresh_token": newRefresh,
	})
}

type logoutBody struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	var body logoutBody
	if err := dec.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json invalido"})
		return
	}
	raw := bearerToken(r)
	var claims *Claims
	if raw != "" {
		c, err := ParseAccessToken(s.app.JWTSecret, raw)
		if err != nil {
			if body.RefreshToken == "" || s.app.RefreshTokens == nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "token invalido"})
				return
			}
			_ = s.app.RefreshTokens.DeleteByPlaintextGlobal(r.Context(), body.RefreshToken)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		claims = c
	} else if body.RefreshToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "authorization ou refresh_token obrigatorio"})
		return
	}
	if claims != nil && claims.ExpiresAt != nil {
		if s.app.RevokedJTI != nil && claims.ID != "" {
			_ = s.app.RevokedJTI.Revoke(r.Context(), claims.ID, claims.ExpiresAt.Time)
		}
		if s.app.RefreshTokens != nil && claims.Subject != "" {
			_ = s.app.RefreshTokens.DeleteAllForVoter(r.Context(), claims.Subject)
		}
	}
	if body.RefreshToken != "" && s.app.RefreshTokens != nil {
		_ = s.app.RefreshTokens.DeleteByPlaintextGlobal(r.Context(), body.RefreshToken)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getElection(w http.ResponseWriter, r *http.Request) {
	id := shared.ElectionID(chi.URLParam(r, "electionID"))
	el, err := s.app.Elections.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	type cand struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var cands []cand
	for _, c := range el.Candidates() {
		cands = append(cands, cand{ID: string(c.ID), Name: c.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         string(el.ID),
		"name":       el.Name,
		"start_at":   el.Period.Start.UTC().Format(time.RFC3339),
		"end_at":     el.Period.End.UTC().Format(time.RFC3339),
		"state":      stateString(el.State),
		"candidates": cands,
	})
}

func stateString(s election.ElectionState) string {
	switch s {
	case election.StateOpen:
		return "open"
	case election.StateClosed:
		return "closed"
	default:
		return "draft"
	}
}

func (s *Server) getResults(w http.ResponseWriter, r *http.Request) {
	id := shared.ElectionID(chi.URLParam(r, "electionID"))
	el, err := s.app.Elections.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if el.State != election.StateClosed {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "eleicao nao encerrada"})
		return
	}
	entries, err := s.app.Ledger.EntriesForElection(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	counts := tally.CountByCandidate(entries, id, el.CandidateIDs())
	out := make([]map[string]any, 0)
	for cid, n := range counts {
		name := el.Candidates()[cid].Name
		out = append(out, map[string]any{"candidate_id": string(cid), "name": name, "votes": n})
	}
	writeJSON(w, http.StatusOK, map[string]any{"election_id": string(id), "totals": out})
}

func (s *Server) getLedger(w http.ResponseWriter, r *http.Request) {
	id := shared.ElectionID(chi.URLParam(r, "electionID"))
	entries, err := s.app.Ledger.EntriesForElection(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var rows []map[string]any
	for _, e := range entries {
		rows = append(rows, map[string]any{
			"election_id":     string(e.ElectionID),
			"candidate_id":    string(e.CandidateID),
			"commitment_hash": e.CommitmentHash,
			"committed_at":    e.CommittedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": rows})
}

func (s *Server) verifyLedger(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Audit.Verify(r.Context()); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"integrity": "ok"})
}

// --- autenticado ---

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	vid, ok := VoterIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nao autenticado"})
		return
	}
	v, err := s.app.Voters.GetByID(r.Context(), shared.VoterID(vid))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "usuario"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":               string(v.ID),
		"institutional_id": string(v.InstitutionalID),
		"name":             v.Name,
		"role":             v.Role,
	})
}

func (s *Server) eligibility(w http.ResponseWriter, r *http.Request) {
	vid, ok := VoterIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nao autenticado"})
		return
	}
	electionID := shared.ElectionID(chi.URLParam(r, "electionID"))
	el, err := s.app.Elections.GetByID(r.Context(), electionID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	v, err := s.app.Voters.GetByID(r.Context(), shared.VoterID(vid))
	if err != nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "eleitor"})
		return
	}
	can := el.AcceptsVotesAt(time.Now().UTC()) && !v.HasParticipated(electionID)
	writeJSON(w, http.StatusOK, map[string]bool{"can_vote": can})
}

type voteBody struct {
	CandidateID string `json:"candidate_id"`
}

func (s *Server) castVote(w http.ResponseWriter, r *http.Request) {
	vid, ok := VoterIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nao autenticado"})
		return
	}
	var body voteBody
	if !readJSON(w, r, &body) {
		return
	}
	electionID := shared.ElectionID(chi.URLParam(r, "electionID"))
	err := s.app.CastVote.Handle(r.Context(), castvote.Command{
		ElectionID:  electionID,
		VoterID:     shared.VoterID(vid),
		CandidateID: shared.CandidateID(body.CandidateID),
	})
	if err != nil {
		if errors.Is(err, identity.ErrVoteAlreadyRecorded) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "voto duplicado"})
			return
		}
		if errors.Is(err, castvote.ErrElectionNotAcceptingVotes) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "eleicao indisponivel"})
			return
		}
		if errors.Is(err, castvote.ErrUnknownCandidate) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "candidato invalido"})
			return
		}
		if errors.Is(err, shared.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "registrado"})
}

// --- admin ---

type createElectionBody struct {
	Name           string   `json:"name"`
	StartAt        string   `json:"start_at"`
	EndAt          string   `json:"end_at"`
	CandidateNames []string `json:"candidates"`
}

func (s *Server) adminCreateElection(w http.ResponseWriter, r *http.Request) {
	var body createElectionBody
	if !readJSON(w, r, &body) {
		return
	}
	start, err1 := time.Parse(time.RFC3339, body.StartAt)
	end, err2 := time.Parse(time.RFC3339, body.EndAt)
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "datas rfc3339"})
		return
	}
	res, err := s.app.CreateElection.Handle(r.Context(), createelection.Command{
		Name: body.Name, Start: start, End: end, CandidateNames: body.CandidateNames,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) adminListElections(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Elections.List(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var out []map[string]any
	for _, el := range list {
		out = append(out, map[string]any{
			"id":       string(el.ID),
			"name":     el.Name,
			"state":    stateString(el.State),
			"start_at": el.Period.Start.UTC().Format(time.RFC3339),
			"end_at":   el.Period.End.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"elections": out})
}

func (s *Server) adminGetElection(w http.ResponseWriter, r *http.Request) {
	s.getElection(w, r)
}

func (s *Server) adminPatchElection(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "nao implementado"})
}

func (s *Server) adminOpenElection(w http.ResponseWriter, r *http.Request) {
	id := shared.ElectionID(chi.URLParam(r, "electionID"))
	if err := s.app.OpenElection.Handle(r.Context(), id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "open"})
}

func (s *Server) adminCloseElection(w http.ResponseWriter, r *http.Request) {
	id := shared.ElectionID(chi.URLParam(r, "electionID"))
	if err := s.app.CloseElection.Handle(r.Context(), id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}
