package testkit

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	castvote "TCC/src/application/cast_vote"
	"TCC/src/domain/election"
	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
)

type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

type seqNonce int

func (s *seqNonce) Next() (string, error) {
	*s++
	return fmt.Sprintf("n%d", *s), nil
}

func TestCastVote_DuplicateVoteRejected(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	clock := fixedClock{t: now}
	var nonces seqNonce

	h, stores := NewMemoryCastVote(clock, &nonces)

	eid := shared.ElectionID("e1")
	vid := shared.VoterID("v1")
	el := election.NewElection(eid, "Reitoria", election.ElectionPeriod{
		Start: now.Add(-time.Hour),
		End:   now.Add(time.Hour),
	})
	cand := el.AddCandidate("Alice")
	if err := el.Open(); err != nil {
		t.Fatal(err)
	}
	if err := stores.Elections.Save(ctx, el); err != nil {
		t.Fatal(err)
	}
	v := identity.NewVoterAccount(vid, shared.InstitutionalID("RA1"), "Eleitor Um", identity.RoleVoter, "hash")
	if err := stores.Voters.Save(ctx, v); err != nil {
		t.Fatal(err)
	}

	cmd := castvote.Command{ElectionID: eid, VoterID: vid, CandidateID: cand}
	if err := h.Handle(ctx, cmd); err != nil {
		t.Fatalf("primeiro voto: %v", err)
	}
	err := h.Handle(ctx, cmd)
	if !errors.Is(err, identity.ErrVoteAlreadyRecorded) {
		t.Fatalf("esperado voto duplicado, obteve %v", err)
	}
}
