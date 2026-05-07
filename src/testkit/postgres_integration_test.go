//go:build integration

package testkit

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
	"TCC/src/infrastructure/config"
	dbmigrate "TCC/src/infrastructure/db"
	httpapi "TCC/src/infrastructure/http"
	"TCC/src/infrastructure/persistence/postgres"
)

func integrationDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		t.Skip("INTEGRATION_DATABASE_URL não definido; defina para rodar testes de integração Postgres")
	}
	return dsn
}

func openIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", integrationDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	return db
}

func resetPublicSchema(ctx context.Context, t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := dbmigrate.ApplyMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestHTTP_LedgerVerifyFailsWhenLedgerTampered(t *testing.T) {
	ctx := context.Background()
	db := openIntegrationDB(t)
	resetPublicSchema(ctx, t, db)

	ledger := &postgres.VoteLedger{DB: db}
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	_, err := ledger.Append(ctx, voting.BallotCommitment{
		ElectionID:     shared.ElectionID("e-int"),
		CandidateID:    shared.CandidateID("c1"),
		CommitmentHash: "commit-a",
		CommittedAt:    now,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ledger.Append(ctx, voting.BallotCommitment{
		ElectionID:     shared.ElectionID("e-int"),
		CandidateID:    shared.CandidateID("c2"),
		CommitmentHash: "commit-b",
		CommittedAt:    now.Add(time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE ledger_entries SET commitment_hash = $1 WHERE id = $2`, "corrompido", 1); err != nil {
		t.Fatal(err)
	}

	app := config.NewPostgresApp(db, "jwt-test-secret")
	srv := httptest.NewServer(httpapi.NewServer(app))
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/v1/ledger/verify")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("esperado 409 Conflict, status %d, corpo %s", resp.StatusCode, string(b))
	}
}

func TestHTTP_LoginBlockedAfterRepeatedWrongPasswords(t *testing.T) {
	ctx := context.Background()
	db := openIntegrationDB(t)
	resetPublicSchema(ctx, t, db)

	app := config.NewPostgresAppWithLoginThrottle(db, "jwt-test-secret", config.LoginThrottle{
		MaxAttempts: 3,
		Lockout:     time.Hour,
	})
	srv := httptest.NewServer(httpapi.NewServer(app))
	t.Cleanup(srv.Close)

	regBody := map[string]string{
		"name":             "Eleitor Int",
		"institutional_id": "RA-INTEG-LOGIN",
		"password":         "certa123",
	}
	regJSON, _ := json.Marshal(regBody)
	regResp, err := http.Post(srv.URL+"/v1/voters", "application/json", bytes.NewReader(regJSON))
	if err != nil {
		t.Fatal(err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusCreated {
		t.Fatalf("cadastro: status %d", regResp.StatusCode)
	}

	loginWrong := func() int {
		body := map[string]string{"institutional_id": "RA-INTEG-LOGIN", "password": "errada"}
		j, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(j))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	for i := 0; i < 3; i++ {
		if c := loginWrong(); c != http.StatusUnauthorized {
			t.Fatalf("falha %d: esperado 401, %d", i+1, c)
		}
	}
	if c := loginWrong(); c != http.StatusTooManyRequests {
		t.Fatalf("após limite: esperado 429, %d", c)
	}

	bodyOK := map[string]string{"institutional_id": "RA-INTEG-LOGIN", "password": "certa123"}
	jOK, _ := json.Marshal(bodyOK)
	respOK, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(jOK))
	if err != nil {
		t.Fatal(err)
	}
	defer respOK.Body.Close()
	if respOK.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("com bloqueio, senha correta ainda deve retornar 429, obteve %d", respOK.StatusCode)
	}
}

func TestHTTP_RefreshAndLogoutRevokesAccess(t *testing.T) {
	ctx := context.Background()
	db := openIntegrationDB(t)
	resetPublicSchema(ctx, t, db)

	app := config.NewPostgresApp(db, "jwt-test-secret")
	srv := httptest.NewServer(httpapi.NewServer(app))
	t.Cleanup(srv.Close)

	regBody := map[string]string{
		"name":             "Eleitor Refresh",
		"institutional_id": "RA-INTEG-REF",
		"password":         "senha-ref-1",
	}
	regJSON, _ := json.Marshal(regBody)
	regResp, err := http.Post(srv.URL+"/v1/voters", "application/json", bytes.NewReader(regJSON))
	if err != nil {
		t.Fatal(err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusCreated {
		t.Fatalf("cadastro: status %d", regResp.StatusCode)
	}

	loginBody := map[string]string{"institutional_id": "RA-INTEG-REF", "password": "senha-ref-1"}
	lj, _ := json.Marshal(loginBody)
	loginResp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(lj))
	if err != nil {
		t.Fatal(err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login: status %d", loginResp.StatusCode)
	}
	var loginOut struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginOut); err != nil {
		t.Fatal(err)
	}
	if loginOut.AccessToken == "" || loginOut.RefreshToken == "" {
		t.Fatal("tokens ausentes")
	}

	refBody := map[string]string{"refresh_token": loginOut.RefreshToken}
	rj, _ := json.Marshal(refBody)
	refResp, err := http.Post(srv.URL+"/v1/auth/refresh", "application/json", bytes.NewReader(rj))
	if err != nil {
		t.Fatal(err)
	}
	defer refResp.Body.Close()
	if refResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(refResp.Body)
		t.Fatalf("refresh: status %d %s", refResp.StatusCode, string(b))
	}
	var refOut struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(refResp.Body).Decode(&refOut); err != nil {
		t.Fatal(err)
	}
	if refOut.AccessToken == "" || refOut.RefreshToken == "" {
		t.Fatal("refresh sem tokens")
	}

	logoutReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/logout", bytes.NewReader([]byte(`{}`)))
	logoutReq.Header.Set("Authorization", "Bearer "+refOut.AccessToken)
	logoutResp, err := http.DefaultClient.Do(logoutReq)
	if err != nil {
		t.Fatal(err)
	}
	defer logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: status %d", logoutResp.StatusCode)
	}

	meReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+refOut.AccessToken)
	meResp, err := http.DefaultClient.Do(meReq)
	if err != nil {
		t.Fatal(err)
	}
	defer meResp.Body.Close()
	if meResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me após logout: esperado 401, %d", meResp.StatusCode)
	}
}
