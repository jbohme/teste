package memory

import (
	"context"

	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
)

// VoterRepository é um adaptador em memória (testes e bootstrap).
type VoterRepository struct {
	byID map[shared.VoterID]*identity.VoterAccount
}

// NewVoterRepository cria repositório vazio.
func NewVoterRepository() *VoterRepository {
	return &VoterRepository{byID: make(map[shared.VoterID]*identity.VoterAccount)}
}

// GetByID retorna cópia do agregado para mutação controlada.
func (r *VoterRepository) GetByID(ctx context.Context, id shared.VoterID) (*identity.VoterAccount, error) {
	v, ok := r.byID[id]
	if !ok {
		return nil, shared.ErrNotFound
	}
	return v.Clone(), nil
}

// GetByInstitutionalID busca pelo RA/matrícula.
func (r *VoterRepository) GetByInstitutionalID(ctx context.Context, id shared.InstitutionalID) (*identity.VoterAccount, error) {
	for _, v := range r.byID {
		if v.InstitutionalID == id {
			return v.Clone(), nil
		}
	}
	return nil, shared.ErrNotFound
}

// Save persiste substituindo pelo estado fornecido.
func (r *VoterRepository) Save(ctx context.Context, v *identity.VoterAccount) error {
	if v == nil {
		return nil
	}
	cp := v.Clone()
	r.byID[cp.ID] = cp
	return nil
}

func (r *VoterRepository) snapshot() map[shared.VoterID]*identity.VoterAccount {
	out := make(map[shared.VoterID]*identity.VoterAccount, len(r.byID))
	for k, v := range r.byID {
		out[k] = v.Clone()
	}
	return out
}

func (r *VoterRepository) restore(m map[shared.VoterID]*identity.VoterAccount) {
	r.byID = make(map[shared.VoterID]*identity.VoterAccount, len(m))
	for k, v := range m {
		r.byID[k] = v.Clone()
	}
}
