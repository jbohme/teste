package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// RevokedJTIStore mantém JTIs revogados até a expiração original do access token.
type RevokedJTIStore struct {
	DB *sql.DB
}

// Revoke registra o JTI; limpa entradas expiradas ocasionalmente.
func (s *RevokedJTIStore) Revoke(ctx context.Context, jti string, accessExpiresAt time.Time) error {
	if s == nil || s.DB == nil {
		return errors.New("revogacao indisponivel")
	}
	if jti == "" {
		return errors.New("jti vazio")
	}
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM revoked_jti WHERE expires_at < NOW()`); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO revoked_jti (jti, expires_at) VALUES ($1, $2)
		ON CONFLICT (jti) DO UPDATE SET expires_at = EXCLUDED.expires_at
	`, jti, accessExpiresAt.UTC())
	return err
}

// IsRevoked verifica se o JTI consta na tabela e ainda não expirou o registro.
func (s *RevokedJTIStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	if s == nil || s.DB == nil || jti == "" {
		return false, nil
	}
	var exp time.Time
	err := s.DB.QueryRowContext(ctx, `
		SELECT expires_at FROM revoked_jti WHERE jti = $1
	`, jti).Scan(&exp)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if time.Now().UTC().After(exp.UTC()) {
		_, _ = s.DB.ExecContext(ctx, `DELETE FROM revoked_jti WHERE jti = $1`, jti)
		return false, nil
	}
	return true, nil
}
