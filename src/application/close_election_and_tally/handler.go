package close_election_and_tally

import (
	"context"

	"TCC/src/domain/election"
	"TCC/src/domain/shared"
)

// Handler encerra a eleição (apuracao derivada via consultas).
type Handler struct {
	Repo election.Repository
}

// Handle aplica transição Open -> Closed.
func (h *Handler) Handle(ctx context.Context, electionID shared.ElectionID) error {
	e, err := h.Repo.GetByID(ctx, electionID)
	if err != nil {
		return err
	}
	if err := e.Close(); err != nil {
		return err
	}
	return h.Repo.Save(ctx, e)
}
