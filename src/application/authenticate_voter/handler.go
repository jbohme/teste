package authenticate_voter

import (
	"context"
	"errors"

	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
)

var ErrInvalidCredentials = errors.New("credenciais invalidas")

// Handler valida senha e expõe dados para emissão de token na camada HTTP.
type Handler struct {
	Repo    identity.Repository
	Hasher  identity.PasswordHasherPort
	Limiter LoginLimiter
}

// Result dados do eleitor após autenticação bem-sucedida.
type Result struct {
	VoterID         string
	InstitutionalID string
	Name            string
	Role            string
}

// Handle verifica credenciais (RF02).
func (h *Handler) Handle(ctx context.Context, cmd Command) (*Result, error) {
	if h.Limiter != nil {
		if err := h.Limiter.CheckAllowed(ctx, cmd.InstitutionalID); err != nil {
			return nil, err
		}
	}
	v, err := h.Repo.GetByInstitutionalID(ctx, shared.InstitutionalID(cmd.InstitutionalID))
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !h.Hasher.Compare(v.PasswordHash, cmd.PasswordPlaintext) {
		if h.Limiter != nil {
			h.Limiter.RegisterFailure(ctx, cmd.InstitutionalID)
		}
		return nil, ErrInvalidCredentials
	}
	if h.Limiter != nil {
		h.Limiter.RegisterSuccess(ctx, cmd.InstitutionalID)
	}
	return &Result{
		VoterID:         string(v.ID),
		InstitutionalID: string(v.InstitutionalID),
		Name:            v.Name,
		Role:            v.Role,
	}, nil
}
