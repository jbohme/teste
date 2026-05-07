package httpapi

import (
	"context"
	"net/http"
	"strings"

	"TCC/src/domain/identity"
	"TCC/src/infrastructure/config"
)

type ctxKey int

const (
	ctxVoterID ctxKey = iota + 1
	ctxRole
)

// VoterIDFromContext retorna o ID do eleitor autenticado.
func VoterIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(ctxVoterID).(string)
	return v, ok
}

// RoleFromContext retorna o papel JWT.
func RoleFromContext(ctx context.Context) (string, bool) {
	r, ok := ctx.Value(ctxRole).(string)
	return r, ok
}

// BearerJWT valida Authorization: Bearer e injeta claims no contexto.
func BearerJWT(secret []byte, revoker config.JTIRevocationPort) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
				http.Error(w, `{"error":"token ausente"}`, http.StatusUnauthorized)
				return
			}
			raw := strings.TrimSpace(h[7:])
			c, err := ParseAccessToken(secret, raw)
			if err != nil {
				http.Error(w, `{"error":"token invalido"}`, http.StatusUnauthorized)
				return
			}
			if c.Subject == "" {
				http.Error(w, `{"error":"token sem subject"}`, http.StatusUnauthorized)
				return
			}
			if revoker != nil && c.ID != "" {
				revoked, err := revoker.IsRevoked(r.Context(), c.ID)
				if err != nil {
					http.Error(w, `{"error":"auth indisponivel"}`, http.StatusServiceUnavailable)
					return
				}
				if revoked {
					http.Error(w, `{"error":"token revogado"}`, http.StatusUnauthorized)
					return
				}
			}
			ctx := context.WithValue(r.Context(), ctxVoterID, c.Subject)
			ctx = context.WithValue(ctx, ctxRole, c.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin exige role admin.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := RoleFromContext(r.Context())
		if !ok || role != identity.RoleAdmin {
			http.Error(w, `{"error":"proibido"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
