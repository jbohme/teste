package election

import (
	"testing"
	"time"

	"TCC/src/domain/shared"
)

func TestElection_AcceptsVotesAt(t *testing.T) {
	start := time.Date(2026, 4, 19, 8, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 19, 18, 0, 0, 0, time.UTC)
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)

	e := NewElection(shared.ElectionID("e1"), "Teste", ElectionPeriod{Start: start, End: end})
	if e.AcceptsVotesAt(now) {
		t.Fatal("draft nao deve aceitar votos")
	}
	if err := e.Open(); err != nil {
		t.Fatal(err)
	}
	if !e.AcceptsVotesAt(now) {
		t.Fatal("aberta dentro do periodo deve aceitar")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if e.AcceptsVotesAt(now) {
		t.Fatal("encerrada nao aceita")
	}
}
