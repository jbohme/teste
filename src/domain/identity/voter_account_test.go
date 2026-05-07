package identity

import (
	"errors"
	"testing"

	"TCC/src/domain/shared"
)

func TestVoterAccount_RecordParticipationTwice(t *testing.T) {
	v := NewVoterAccount(shared.VoterID("v1"), shared.InstitutionalID("RA1"), "Nome", RoleVoter, "hash")
	eid := shared.ElectionID("e1")
	if err := v.RecordParticipation(eid); err != nil {
		t.Fatal(err)
	}
	err := v.RecordParticipation(eid)
	if !errors.Is(err, ErrVoteAlreadyRecorded) {
		t.Fatalf("esperado ErrVoteAlreadyRecorded, obteve %v", err)
	}
}
