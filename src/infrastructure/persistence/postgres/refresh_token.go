package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	cryptoinfra "TCC/src/infrastructure/crypto"
)

// RefreshTokenStore persiste refresh tokens como SHA-256 hex.
type RefreshTokenStore struct {
	DB *sql.DB
}

func hashRefreshToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// Create armazena o hash do token opaco.
func (s *RefreshTokenStore) Create(ctx context.Context, voterID, plaintext string, expiresAt time.Time) error {
	if s == nil || s.DB == nil {
		return errors.New("refresh token store indisponivel")
	}
	h := hashRefreshToken(plaintext)
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO refresh_tokens (voter_id, token_hash, expires_at) VALUES ($1, $2, $3)
	`, voterID, h, expiresAt.UTC())
	return err
}

// ValidateAndRotate confirma o token, apaga-o e emite um novo opaco.
func (s *RefreshTokenStore) ValidateAndRotate(ctx context.Context, oldPlaintext string, newExpiresAt time.Time) (voterID, newPlaintext string, err error) {
	if s == nil || s.DB == nil {
		return "", "", errors.New("refresh token store indisponivel")
	}
	if oldPlaintext == "" {
		return "", "", errors.New("refresh invalido")
	}
	oldHash := hashRefreshToken(oldPlaintext)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = tx.Rollback() }()

	var vid string
	err = tx.QueryRowContext(ctx, `
		DELETE FROM refresh_tokens
		WHERE token_hash = $1 AND expires_at > NOW()
		RETURNING voter_id
	`, oldHash).Scan(&vid)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", errors.New("refresh invalido")
	}
	if err != nil {
		return "", "", err
	}
	newPlain, err := cryptoinfra.RandomOpaqueToken()
	if err != nil {
		return "", "", err
	}
	newHash := hashRefreshToken(newPlain)
	_, err = tx.ExecContext(ctx, `
		INSERT INTO refresh_tokens (voter_id, token_hash, expires_at) VALUES ($1, $2, $3)
	`, vid, newHash, newExpiresAt.UTC())
	if err != nil {
		return "", "", err
	}
	if err := tx.Commit(); err != nil {
		return "", "", err
	}
	return vid, newPlain, nil
}

// DeleteAllForVoter remove todas as sessões de refresh do eleitor.
func (s *RefreshTokenStore) DeleteAllForVoter(ctx context.Context, voterID string) error {
	if s == nil || s.DB == nil {
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE voter_id = $1`, voterID)
	return err
}

// DeleteByPlaintext remove um token específico se pertencer ao eleitor.
func (s *RefreshTokenStore) DeleteByPlaintext(ctx context.Context, voterID, plaintext string) error {
	if s == nil || s.DB == nil {
		return nil
	}
	h := hashRefreshToken(plaintext)
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM refresh_tokens WHERE voter_id = $1 AND token_hash = $2
	`, voterID, h)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("refresh nao encontrado")
	}
	return nil
}

// DeleteByPlaintextGlobal remove um refresh token pelo valor opaco (logout sem access token).
func (s *RefreshTokenStore) DeleteByPlaintextGlobal(ctx context.Context, plaintext string) error {
	if s == nil || s.DB == nil || plaintext == "" {
		return nil
	}
	h := hashRefreshToken(plaintext)
	_, err := s.DB.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE token_hash = $1`, h)
	return err
}
