package postgres

import (
	"context"
	"database/sql"
	"time"

	"TCC/src/domain/election"
	"TCC/src/domain/shared"
)

// ElectionRepository persiste Election em PostgreSQL.
type ElectionRepository struct {
	DB *sql.DB
}

func stateToInt(s election.ElectionState) int {
	switch s {
	case election.StateDraft:
		return 0
	case election.StateOpen:
		return 1
	case election.StateClosed:
		return 2
	default:
		return 0
	}
}

func intToState(i int) election.ElectionState {
	switch i {
	case 1:
		return election.StateOpen
	case 2:
		return election.StateClosed
	default:
		return election.StateDraft
	}
}

// GetByID carrega eleição e candidatos.
func (r *ElectionRepository) GetByID(ctx context.Context, id shared.ElectionID) (*election.Election, error) {
	q := Conn(ctx, r.DB)
	row := q.QueryRowContext(ctx, `SELECT name, start_at, end_at, state, next_cand_seq FROM elections WHERE id = $1`, string(id))
	var name string
	var start, end time.Time
	var st, nextSeq int
	if err := row.Scan(&name, &start, &end, &st, &nextSeq); err != nil {
		if err == sql.ErrNoRows {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT candidate_id, name, seq FROM candidates WHERE election_id = $1 ORDER BY seq`, string(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cmap := make(map[shared.CandidateID]election.Candidate)
	for rows.Next() {
		var cid, cname string
		var seqIgnored int
		if err := rows.Scan(&cid, &cname, &seqIgnored); err != nil {
			return nil, err
		}
		cmap[shared.CandidateID(cid)] = election.Candidate{ID: shared.CandidateID(cid), Name: cname}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	el := election.NewElection(id, name, election.ElectionPeriod{Start: start, End: end})
	el.HydrateFromStore(intToState(st), nextSeq, cmap)
	return el, nil
}

// List retorna todas as eleições.
func (r *ElectionRepository) List(ctx context.Context) ([]*election.Election, error) {
	q := Conn(ctx, r.DB)
	rows, err := q.QueryContext(ctx, `SELECT id FROM elections ORDER BY start_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]*election.Election, 0, len(ids))
	for _, id := range ids {
		el, err := r.GetByID(ctx, shared.ElectionID(id))
		if err != nil {
			return nil, err
		}
		out = append(out, el)
	}
	return out, nil
}

// Save persiste eleição e substitui candidatos.
func (r *ElectionRepository) Save(ctx context.Context, e *election.Election) error {
	if e == nil {
		return nil
	}
	q := Conn(ctx, r.DB)
	_, err := q.ExecContext(ctx, `
		INSERT INTO elections (id, name, start_at, end_at, state, next_cand_seq)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			start_at = EXCLUDED.start_at,
			end_at = EXCLUDED.end_at,
			state = EXCLUDED.state,
			next_cand_seq = EXCLUDED.next_cand_seq`,
		string(e.ID), e.Name, e.Period.Start, e.Period.End, stateToInt(e.State), e.NextCandSequence(),
	)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM candidates WHERE election_id = $1`, string(e.ID)); err != nil {
		return err
	}
	for id, c := range e.Candidates() {
		seq := seqFromCandidateID(id, e.ID)
		if _, err := q.ExecContext(ctx,
			`INSERT INTO candidates (election_id, candidate_id, name, seq) VALUES ($1, $2, $3, $4)`,
			string(e.ID), string(id), c.Name, seq,
		); err != nil {
			return err
		}
	}
	return nil
}

func seqFromCandidateID(cid shared.CandidateID, eid shared.ElectionID) int {
	s := string(cid)
	prefix := string(eid) + "-c"
	if len(s) <= len(prefix) {
		return 0
	}
	n := 0
	for i := len(prefix); i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
