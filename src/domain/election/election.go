package election

import (
	"fmt"
	"time"

	"TCC/src/domain/shared"
)

// Election é o agregado raiz do contexto GestaoEleicao.
type Election struct {
	ID          shared.ElectionID
	Name        string
	Period      ElectionPeriod
	State       ElectionState
	candidates  map[shared.CandidateID]Candidate
	nextCandSeq int
}

// NewElection cria eleição em rascunho.
func NewElection(id shared.ElectionID, name string, period ElectionPeriod) *Election {
	return &Election{
		ID:         id,
		Name:       name,
		Period:     period,
		State:      StateDraft,
		candidates: make(map[shared.CandidateID]Candidate),
	}
}

// AddCandidate adiciona candidato e retorna o ID gerado.
func (e *Election) AddCandidate(name string) shared.CandidateID {
	e.nextCandSeq++
	id := shared.CandidateID(fmt.Sprintf("%s-c%d", e.ID, e.nextCandSeq))
	e.candidates[id] = Candidate{ID: id, Name: name}
	return id
}

// Candidates retorna cópia do mapa de candidatos.
func (e *Election) Candidates() map[shared.CandidateID]Candidate {
	out := make(map[shared.CandidateID]Candidate, len(e.candidates))
	for k, v := range e.candidates {
		out[k] = v
	}
	return out
}

// CandidateIDs retorna o conjunto de IDs (útil para apuração).
func (e *Election) CandidateIDs() map[shared.CandidateID]struct{} {
	out := make(map[shared.CandidateID]struct{}, len(e.candidates))
	for id := range e.candidates {
		out[id] = struct{}{}
	}
	return out
}

// Open coloca a eleição em votação (a partir de rascunho).
func (e *Election) Open() error {
	if e.State != StateDraft {
		return fmt.Errorf("%w: esperado draft", ErrInvalidStateTransition)
	}
	e.State = StateOpen
	return nil
}

// Close encerra a eleição.
func (e *Election) Close() error {
	if e.State != StateOpen {
		return fmt.Errorf("%w: esperado open", ErrInvalidStateTransition)
	}
	e.State = StateClosed
	return nil
}

// AcceptsVotesAt indica se a eleição pode receber votos no instante informado.
func (e *Election) AcceptsVotesAt(now time.Time) bool {
	return e.State == StateOpen && e.Period.Contains(now)
}

// HydrateFromStore restaura estado completo a partir da persistência.
func (e *Election) HydrateFromStore(state ElectionState, nextSeq int, cands map[shared.CandidateID]Candidate) {
	e.State = state
	e.nextCandSeq = nextSeq
	e.candidates = make(map[shared.CandidateID]Candidate, len(cands))
	for k, v := range cands {
		e.candidates[k] = v
	}
}

// NextCandSequence expõe o contador interno de sequência de candidatos.
func (e *Election) NextCandSequence() int {
	return e.nextCandSeq
}

// Clone retorna cópia profunda para transações em memória.
func (e *Election) Clone() *Election {
	if e == nil {
		return nil
	}
	cp := *e
	cp.candidates = make(map[shared.CandidateID]Candidate, len(e.candidates))
	for k, v := range e.candidates {
		cp.candidates[k] = v
	}
	return &cp
}
