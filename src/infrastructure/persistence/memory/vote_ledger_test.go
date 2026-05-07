package memory

import (
	"context"
	"testing"
	"time"

	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

func TestVoteLedger_VerifyChain(t *testing.T) {
	ctx := context.Background()
	l := NewVoteLedger()
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	c1 := voting.NewBallotCommitment(shared.ElectionID("e1"), shared.CandidateID("c1"), now, "n1")
	if _, err := l.Append(ctx, c1); err != nil {
		t.Fatal(err)
	}
	c2 := voting.NewBallotCommitment(shared.ElectionID("e1"), shared.CandidateID("c2"), now, "n2")
	if _, err := l.Append(ctx, c2); err != nil {
		t.Fatal(err)
	}
	if err := l.VerifyChain(ctx); err != nil {
		t.Fatal(err)
	}
}
