package election

import "TCC/src/domain/shared"

// Candidate representa uma opção de voto na eleição.
type Candidate struct {
	ID   shared.CandidateID
	Name string
}
