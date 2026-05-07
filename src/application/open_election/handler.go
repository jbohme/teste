package open_election

import (
	"context"

	"TCC/src/domain/election"
	"TCC/src/domain/shared"
)

// Handler abre eleição para votação.
type Handler struct {
	Repo election.Repository
}

// Handle aplica transição Draft -> Open.
func (h *Handler) Handle(ctx context.Context, electionID shared.ElectionID) error {
	e, err := h.Repo.GetByID(ctx, electionID)
	if err != nil {
		return err
	}
	if err := e.Open(); err != nil {
		return err
	}
	return h.Repo.Save(ctx, e)
}
