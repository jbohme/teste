package postgres

import (
	"context"

	authenticatevoter "TCC/src/application/authenticate_voter"
	"TCC/src/infrastructure/security"
)

// LoginBruteforceLimiter adapta LoginBruteforce ao LoginLimiter da aplicação (RF02).
type LoginBruteforceLimiter struct {
	BF *LoginBruteforce
}

// CheckAllowed consulta bloqueio por institutional_id + IP do contexto.
func (l *LoginBruteforceLimiter) CheckAllowed(ctx context.Context, institutionalID string) error {
	if l == nil || l.BF == nil {
		return nil
	}
	ip := authenticatevoter.ClientIPFromContext(ctx)
	locked, err := l.BF.IsLocked(ctx, institutionalID, ip)
	if err != nil {
		return err
	}
	if locked {
		return security.ErrAccountLocked
	}
	return nil
}

// RegisterFailure incrementa falhas após senha incorreta (usuário existente).
func (l *LoginBruteforceLimiter) RegisterFailure(ctx context.Context, institutionalID string) {
	if l == nil || l.BF == nil {
		return
	}
	ip := authenticatevoter.ClientIPFromContext(ctx)
	_, _ = l.BF.RecordFailure(ctx, institutionalID, ip)
}

// RegisterSuccess limpa o contador após login válido.
func (l *LoginBruteforceLimiter) RegisterSuccess(ctx context.Context, institutionalID string) {
	if l == nil || l.BF == nil {
		return
	}
	ip := authenticatevoter.ClientIPFromContext(ctx)
	_ = l.BF.ClearOnSuccess(ctx, institutionalID, ip)
}
