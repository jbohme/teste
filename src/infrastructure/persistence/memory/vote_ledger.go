package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

type chainEntry struct {
	PrevHash   string
	RecordHash string
	Commitment voting.BallotCommitment
}

type ledgerSnapshot struct {
	entries  []chainEntry
	lastHash string
}

// VoteLedger implementa voting.VoteLedgerPort com encadeamento por hash (simulação).
type VoteLedger struct {
	entries  []chainEntry
	lastHash string
}

// NewVoteLedger cria ledger vazio (gênesis com lastHash "").
func NewVoteLedger() *VoteLedger {
	return &VoteLedger{}
}

// Append adiciona registro e retorna o hash do registro.
func (l *VoteLedger) Append(ctx context.Context, c voting.BallotCommitment) (string, error) {
	payload := fmt.Sprintf("%s|%s|%s|%s", l.lastHash, c.CommitmentHash, c.ElectionID, c.CandidateID)
	sum := sha256.Sum256([]byte(payload))
	recordHash := hex.EncodeToString(sum[:])
	l.entries = append(l.entries, chainEntry{
		PrevHash:   l.lastHash,
		RecordHash: recordHash,
		Commitment: c,
	})
	l.lastHash = recordHash
	return recordHash, nil
}

// VerifyChain valida encadeamento e integridade recalculada.
func (l *VoteLedger) VerifyChain(ctx context.Context) error {
	prev := ""
	for _, e := range l.entries {
		payload := fmt.Sprintf("%s|%s|%s|%s", prev, e.Commitment.CommitmentHash, e.Commitment.ElectionID, e.Commitment.CandidateID)
		sum := sha256.Sum256([]byte(payload))
		want := hex.EncodeToString(sum[:])
		if e.PrevHash != prev || e.RecordHash != want {
			return fmt.Errorf("entrada corrompida na posicao com prev=%s", prev)
		}
		prev = e.RecordHash
	}
	return nil
}

// EntriesForElection retorna compromissos da eleição.
func (l *VoteLedger) EntriesForElection(ctx context.Context, electionID shared.ElectionID) ([]voting.BallotCommitment, error) {
	var out []voting.BallotCommitment
	for _, e := range l.entries {
		if e.Commitment.ElectionID == electionID {
			out = append(out, e.Commitment)
		}
	}
	return out, nil
}

func (l *VoteLedger) snapshot() ledgerSnapshot {
	cp := make([]chainEntry, len(l.entries))
	copy(cp, l.entries)
	return ledgerSnapshot{entries: cp, lastHash: l.lastHash}
}

func (l *VoteLedger) restore(s ledgerSnapshot) {
	l.entries = append([]chainEntry(nil), s.entries...)
	l.lastHash = s.lastHash
}
