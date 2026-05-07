package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"TCC/src/domain/shared"
	"TCC/src/domain/voting"
)

// VoteLedger implementa voting.VoteLedgerPort em PostgreSQL.
type VoteLedger struct {
	DB *sql.DB
}

// Append registra compromisso com encadeamento por hash.
func (l *VoteLedger) Append(ctx context.Context, c voting.BallotCommitment) (string, error) {
	q := Conn(ctx, l.DB)
	if _, err := q.ExecContext(ctx, `LOCK TABLE ledger_entries IN ACCESS EXCLUSIVE MODE`); err != nil {
		return "", err
	}
	var prev string
	row := q.QueryRowContext(ctx, `SELECT COALESCE((SELECT record_hash FROM ledger_entries ORDER BY id DESC LIMIT 1), '')`)
	if err := row.Scan(&prev); err != nil {
		return "", err
	}
	payload := fmt.Sprintf("%s|%s|%s|%s", prev, c.CommitmentHash, c.ElectionID, c.CandidateID)
	sum := sha256.Sum256([]byte(payload))
	recordHash := hex.EncodeToString(sum[:])
	_, err := q.ExecContext(ctx, `
		INSERT INTO ledger_entries (prev_hash, record_hash, election_id, candidate_id, commitment_hash, committed_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		prev, recordHash, string(c.ElectionID), string(c.CandidateID), c.CommitmentHash, c.CommittedAt,
	)
	if err != nil {
		return "", err
	}
	return recordHash, nil
}

// VerifyChain valida toda a cadeia.
func (l *VoteLedger) VerifyChain(ctx context.Context) error {
	q := Conn(ctx, l.DB)
	rows, err := q.QueryContext(ctx, `
		SELECT prev_hash, record_hash, election_id, candidate_id, commitment_hash, committed_at
		FROM ledger_entries ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	prev := ""
	for rows.Next() {
		var ph, rh, eid, cid, ch string
		var at time.Time
		if err := rows.Scan(&ph, &rh, &eid, &cid, &ch, &at); err != nil {
			return err
		}
		payload := fmt.Sprintf("%s|%s|%s|%s", prev, ch, eid, cid)
		sum := sha256.Sum256([]byte(payload))
		want := hex.EncodeToString(sum[:])
		if ph != prev || rh != want {
			return fmt.Errorf("ledger corrompido perto de prev=%s", prev)
		}
		prev = rh
	}
	return rows.Err()
}

// EntriesForElection retorna compromissos anônimos da eleição.
func (l *VoteLedger) EntriesForElection(ctx context.Context, electionID shared.ElectionID) ([]voting.BallotCommitment, error) {
	q := Conn(ctx, l.DB)
	rows, err := q.QueryContext(ctx, `
		SELECT election_id, candidate_id, commitment_hash, committed_at
		FROM ledger_entries WHERE election_id = $1 ORDER BY id`, string(electionID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []voting.BallotCommitment
	for rows.Next() {
		var eid, cid, ch string
		var at time.Time
		if err := rows.Scan(&eid, &cid, &ch, &at); err != nil {
			return nil, err
		}
		out = append(out, voting.BallotCommitment{
			ElectionID:     shared.ElectionID(eid),
			CandidateID:    shared.CandidateID(cid),
			CommitmentHash: ch,
			CommittedAt:    at,
		})
	}
	return out, rows.Err()
}
