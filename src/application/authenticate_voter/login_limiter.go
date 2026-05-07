package authenticate_voter

import "context"

// LoginLimiter protege contra força bruta em credenciais válidas (usuário existe, senha errada).
type LoginLimiter interface {
	CheckAllowed(ctx context.Context, institutionalID string) error
	RegisterFailure(ctx context.Context, institutionalID string)
	RegisterSuccess(ctx context.Context, institutionalID string)
}
