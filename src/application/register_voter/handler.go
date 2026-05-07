package register_voter

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
)

// Handler cadastra eleitor com hash de senha.
type Handler struct {
	Repo   identity.Repository
	Hasher identity.PasswordHasherPort
}

// Result contém identificadores públicos após cadastro.
type Result struct {
	ID              string `json:"id"`
	InstitutionalID string `json:"institutional_id"`
	Name            string `json:"name"`
	Role            string `json:"role"`
}

// Handle persiste novo eleitor com papel voter.
func (h *Handler) Handle(ctx context.Context, cmd Command) (*Result, error) {
	if cmd.Name == "" || cmd.InstitutionalID == "" || cmd.PasswordPlaintext == "" {
		return nil, errors.New("campos obrigatorios ausentes")
	}
	_, err := h.Repo.GetByInstitutionalID(ctx, shared.InstitutionalID(cmd.InstitutionalID))
	if err == nil {
		return nil, identity.ErrInstitutionalIDTaken
	}
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		return nil, err
	}
	hash, err := h.Hasher.Hash(cmd.PasswordPlaintext)
	if err != nil {
		return nil, err
	}
	id := shared.VoterID(uuid.NewString())
	v := identity.NewVoterAccount(id, shared.InstitutionalID(cmd.InstitutionalID), cmd.Name, identity.RoleVoter, hash)
	if err := h.Repo.Save(ctx, v); err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return nil, identity.ErrInstitutionalIDTaken
		}
		return nil, err
	}
	return &Result{
		ID:              string(id),
		InstitutionalID: cmd.InstitutionalID,
		Name:            cmd.Name,
		Role:            identity.RoleVoter,
	}, nil
}
