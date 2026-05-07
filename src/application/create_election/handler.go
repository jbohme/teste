package create_election

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"TCC/src/domain/election"
	"TCC/src/domain/shared"
)

// Handler cria eleição em rascunho com candidatos.
type Handler struct {
	Repo election.Repository
}

// Result identificador da eleição criada.
type Result struct {
	ElectionID string `json:"election_id"`
}

// Handle valida período e persiste.
func (h *Handler) Handle(ctx context.Context, cmd Command) (*Result, error) {
	if cmd.Name == "" {
		return nil, errors.New("nome obrigatorio")
	}
	if len(cmd.CandidateNames) == 0 {
		return nil, errors.New("lista de candidatos obrigatoria")
	}
	if !cmd.End.After(cmd.Start) {
		return nil, errors.New("data fim deve ser apos inicio")
	}
	id := shared.ElectionID(uuid.NewString())
	e := election.NewElection(id, cmd.Name, election.ElectionPeriod{Start: cmd.Start, End: cmd.End})
	for _, n := range cmd.CandidateNames {
		if n == "" {
			continue
		}
		e.AddCandidate(n)
	}
	if err := h.Repo.Save(ctx, e); err != nil {
		return nil, err
	}
	return &Result{ElectionID: string(id)}, nil
}
