package voting

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"TCC/src/domain/shared"
)

// BallotCommitment descreve o que é persistido no registro imutável (sem VoterID).
type BallotCommitment struct {
	ElectionID     shared.ElectionID
	CandidateID    shared.CandidateID
	CommitmentHash string
	CommittedAt    time.Time
}

// NewBallotCommitment monta o compromisso com hash SHA-256 do conteúdo público + nonce.
func NewBallotCommitment(electionID shared.ElectionID, candidateID shared.CandidateID, now time.Time, nonce string) BallotCommitment {
	payload := fmt.Sprintf("%s|%s|%s", electionID, candidateID, nonce)
	sum := sha256.Sum256([]byte(payload))
	return BallotCommitment{
		ElectionID:     electionID,
		CandidateID:    candidateID,
		CommitmentHash: hex.EncodeToString(sum[:]),
		CommittedAt:    now,
	}
}
