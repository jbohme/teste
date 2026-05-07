package authenticate_voter

import (
	"context"
	"errors"
	"testing"
	"time"

	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
	"TCC/src/infrastructure/persistence/memory"
	"TCC/src/infrastructure/security"
)

type stubHasher struct{}

func (stubHasher) Hash(plain string) (string, error) { return "stub:" + plain, nil }

func (stubHasher) Compare(hashedPassword, plainPassword string) bool {
	return hashedPassword == "stub:"+plainPassword
}

func TestHandle_LoginLimiterBlocksAfterConsecutiveFailures(t *testing.T) {
	ctx := context.Background()
	repo := memory.NewVoterRepository()
	hsh := stubHasher{}
	hash, err := hsh.Hash("segredo")
	if err != nil {
		t.Fatal(err)
	}
	v := identity.NewVoterAccount(shared.VoterID("v1"), shared.InstitutionalID("RA100"), "Nome", identity.RoleVoter, hash)
	if err := repo.Save(ctx, v); err != nil {
		t.Fatal(err)
	}

	h := &Handler{
		Repo:    repo,
		Hasher:  hsh,
		Limiter: security.NewMemoryLoginLimiter(3, time.Hour, nil),
	}

	bad := Command{InstitutionalID: "RA100", PasswordPlaintext: "errado"}
	for i := 0; i < 3; i++ {
		_, err := h.Handle(ctx, bad)
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("tentativa %d: esperado ErrInvalidCredentials, %v", i+1, err)
		}
	}
	_, err = h.Handle(ctx, bad)
	if !errors.Is(err, security.ErrAccountLocked) {
		t.Fatalf("esperado ErrAccountLocked, obteve %v", err)
	}

	ok := Command{InstitutionalID: "RA100", PasswordPlaintext: "segredo"}
	_, err = h.Handle(ctx, ok)
	if !errors.Is(err, security.ErrAccountLocked) {
		t.Fatalf("com bloqueio ativo, senha correta ainda deve retornar ErrAccountLocked, obteve %v", err)
	}
}

func TestHandle_SuccessClearsLoginLimiter(t *testing.T) {
	ctx := context.Background()
	repo := memory.NewVoterRepository()
	hsh := stubHasher{}
	hash, err := hsh.Hash("segredo")
	if err != nil {
		t.Fatal(err)
	}
	v := identity.NewVoterAccount(shared.VoterID("v2"), shared.InstitutionalID("RA200"), "Nome", identity.RoleVoter, hash)
	if err := repo.Save(ctx, v); err != nil {
		t.Fatal(err)
	}

	h := &Handler{
		Repo:    repo,
		Hasher:  hsh,
		Limiter: security.NewMemoryLoginLimiter(3, time.Hour, nil),
	}

	bad := Command{InstitutionalID: "RA200", PasswordPlaintext: "errado"}
	_, err = h.Handle(ctx, bad)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("primeira falha: esperado ErrInvalidCredentials, %v", err)
	}
	_, err = h.Handle(ctx, bad)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("segunda falha: esperado ErrInvalidCredentials, %v", err)
	}
	ok := Command{InstitutionalID: "RA200", PasswordPlaintext: "segredo"}
	res, err := h.Handle(ctx, ok)
	if err != nil || res == nil {
		t.Fatalf("login ok: %v", err)
	}
	_, err = h.Handle(ctx, bad)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("após reset falha1: %v", err)
	}
	_, err = h.Handle(ctx, bad)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("após reset falha2: %v", err)
	}
}
