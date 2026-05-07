package tally

import (
	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

// CountByCandidate agrega votos do ledger para uma eleição, apenas para candidatos válidos.
func CountByCandidate(entries []voting.BallotCommitment, electionID shared.ElectionID, allowed map[shared.CandidateID]struct{}) map[shared.CandidateID]int {
	out := make(map[shared.CandidateID]int)
	for _, e := range entries {
		if e.ElectionID != electionID {
			continue
		}
		if _, ok := allowed[e.CandidateID]; !ok {
			continue
		}
		out[e.CandidateID]++
	}
	return out
}
