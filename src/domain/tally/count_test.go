package tally

import (
	"testing"
	"time"

	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

func TestCountByCandidate(t *testing.T) {
	eid := shared.ElectionID("e1")
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	c1 := shared.CandidateID("c1")
	c2 := shared.CandidateID("c2")
	allowed := map[shared.CandidateID]struct{}{c1: {}, c2: {}}
	entries := []voting.BallotCommitment{
		voting.NewBallotCommitment(eid, c1, now, "a"),
		voting.NewBallotCommitment(eid, c1, now, "b"),
		voting.NewBallotCommitment(eid, c2, now, "c"),
	}
	got := CountByCandidate(entries, eid, allowed)
	if got[c1] != 2 || got[c2] != 1 {
		t.Fatalf("apuracao incorreta: %#v", got)
	}
}
