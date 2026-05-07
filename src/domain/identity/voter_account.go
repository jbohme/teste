package identity

import (
	"fmt"

	"TCC/src/domain/shared"
)

// RoleVoter e RoleAdmin identificam o papel da conta (RF02 / administração).
const (
	RoleVoter = "voter"
	RoleAdmin = "admin"
)

// VoterAccount é o agregado raiz do contexto IdentidadeEleitor.
type VoterAccount struct {
	ID              shared.VoterID
	InstitutionalID shared.InstitutionalID
	Name            string
	Role            string
	PasswordHash    string
	participatedIn  map[shared.ElectionID]struct{}
}

// NewVoterAccount cria um eleitor; passwordHash deve vir já processado pela aplicação (hash).
func NewVoterAccount(id shared.VoterID, inst shared.InstitutionalID, name, role, passwordHash string) *VoterAccount {
	if role == "" {
		role = RoleVoter
	}
	return &VoterAccount{
		ID:              id,
		InstitutionalID: inst,
		Name:            name,
		Role:            role,
		PasswordHash:    passwordHash,
		participatedIn:  make(map[shared.ElectionID]struct{}),
	}
}

// RecordParticipation marca que o eleitor já votou na eleição indicada.
func (v *VoterAccount) RecordParticipation(electionID shared.ElectionID) error {
	if _, ok := v.participatedIn[electionID]; ok {
		return fmt.Errorf("election %s: %w", electionID, ErrVoteAlreadyRecorded)
	}
	v.participatedIn[electionID] = struct{}{}
	return nil
}

// HasParticipated indica se o direito de voto já foi exercido na eleição.
func (v *VoterAccount) HasParticipated(electionID shared.ElectionID) bool {
	_, ok := v.participatedIn[electionID]
	return ok
}

// ParticipatedElectionIDs lista eleições em que o eleitor já votou (para persistência).
func (v *VoterAccount) ParticipatedElectionIDs() []shared.ElectionID {
	out := make([]shared.ElectionID, 0, len(v.participatedIn))
	for e := range v.participatedIn {
		out = append(out, e)
	}
	return out
}

// RehydrateVoter reconstrói o agregado a partir da persistência (sem revalidar senha).
func RehydrateVoter(id shared.VoterID, inst shared.InstitutionalID, name, role, hash string, participated []shared.ElectionID) *VoterAccount {
	v := &VoterAccount{
		ID:              id,
		InstitutionalID: inst,
		Name:            name,
		Role:            role,
		PasswordHash:    hash,
		participatedIn:  make(map[shared.ElectionID]struct{}, len(participated)),
	}
	for _, e := range participated {
		v.participatedIn[e] = struct{}{}
	}
	if v.Role == "" {
		v.Role = RoleVoter
	}
	return v
}

// Clone retorna cópia profunda para transações em memória.
func (v *VoterAccount) Clone() *VoterAccount {
	if v == nil {
		return nil
	}
	cp := *v
	cp.participatedIn = make(map[shared.ElectionID]struct{}, len(v.participatedIn))
	for k := range v.participatedIn {
		cp.participatedIn[k] = struct{}{}
	}
	return &cp
}
