package config

import (
	"context"
	"time"
)

// RefreshTokenPort armazena refresh tokens opacos (hash) associados ao eleitor.
type RefreshTokenPort interface {
	Create(ctx context.Context, voterID, plaintext string, expiresAt time.Time) error
	// ValidateAndRotate valida o token atual, remove-o e cria um novo par opaco.
	ValidateAndRotate(ctx context.Context, oldPlaintext string, newExpiresAt time.Time) (voterID, newPlaintext string, err error)
	DeleteAllForVoter(ctx context.Context, voterID string) error
	DeleteByPlaintext(ctx context.Context, voterID, plaintext string) error
	DeleteByPlaintextGlobal(ctx context.Context, plaintext string) error
}

// JTIRevocationPort permite invalidar access tokens antes do exp (logout).
type JTIRevocationPort interface {
	Revoke(ctx context.Context, jti string, accessExpiresAt time.Time) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
}
