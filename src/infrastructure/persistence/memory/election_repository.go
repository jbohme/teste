package memory

import (
	"context"

	"TCC/src/domain/election"
	"TCC/src/domain/shared"
)

// ElectionRepository é um adaptador em memória.
type ElectionRepository struct {
	byID map[shared.ElectionID]*election.Election
}

// NewElectionRepository cria repositório vazio.
func NewElectionRepository() *ElectionRepository {
	return &ElectionRepository{byID: make(map[shared.ElectionID]*election.Election)}
}

// GetByID retorna cópia do agregado.
func (r *ElectionRepository) GetByID(ctx context.Context, id shared.ElectionID) (*election.Election, error) {
	e, ok := r.byID[id]
	if !ok {
		return nil, shared.ErrNotFound
	}
	return e.Clone(), nil
}

// List retorna todas as eleições (cópias).
func (r *ElectionRepository) List(ctx context.Context) ([]*election.Election, error) {
	out := make([]*election.Election, 0, len(r.byID))
	for _, e := range r.byID {
		out = append(out, e.Clone())
	}
	return out, nil
}

// Save persiste o agregado.
func (r *ElectionRepository) Save(ctx context.Context, e *election.Election) error {
	if e == nil {
		return nil
	}
	cp := e.Clone()
	r.byID[cp.ID] = cp
	return nil
}
