package cast_vote

import "TCC/src/domain/shared"

// Command representa a intenção de votar (camada de aplicação).
type Command struct {
	ElectionID  shared.ElectionID
	VoterID     shared.VoterID
	CandidateID shared.CandidateID
}
