package postgres

import (
	"context"
	"database/sql"

	"TCC/src/domain/identity"
	"TCC/src/domain/shared"
)

// VoterRepository persiste VoterAccount em PostgreSQL.
type VoterRepository struct {
	DB *sql.DB
}

// GetByID carrega eleitor e participações.
func (r *VoterRepository) GetByID(ctx context.Context, id shared.VoterID) (*identity.VoterAccount, error) {
	q := Conn(ctx, r.DB)
	row := q.QueryRowContext(ctx, `SELECT institutional_id, name, role, password_hash FROM voters WHERE id = $1`, string(id))
	var inst, name, role, hash string
	if err := row.Scan(&inst, &name, &role, &hash); err != nil {
		if err == sql.ErrNoRows {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT election_id FROM voter_participation WHERE voter_id = $1`, string(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var parts []shared.ElectionID
	for rows.Next() {
		var eid string
		if err := rows.Scan(&eid); err != nil {
			return nil, err
		}
		parts = append(parts, shared.ElectionID(eid))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return identity.RehydrateVoter(id, shared.InstitutionalID(inst), name, role, hash, parts), nil
}

// GetByInstitutionalID busca por RA/matrícula.
func (r *VoterRepository) GetByInstitutionalID(ctx context.Context, id shared.InstitutionalID) (*identity.VoterAccount, error) {
	q := Conn(ctx, r.DB)
	row := q.QueryRowContext(ctx, `SELECT id FROM voters WHERE institutional_id = $1`, string(id))
	var vid string
	if err := row.Scan(&vid); err != nil {
		if err == sql.ErrNoRows {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	return r.GetByID(ctx, shared.VoterID(vid))
}

// Save upserta eleitor e substitui participações.
func (r *VoterRepository) Save(ctx context.Context, v *identity.VoterAccount) error {
	if v == nil {
		return nil
	}
	q := Conn(ctx, r.DB)
	_, err := q.ExecContext(ctx, `
		INSERT INTO voters (id, institutional_id, name, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			institutional_id = EXCLUDED.institutional_id,
			name = EXCLUDED.name,
			password_hash = EXCLUDED.password_hash,
			role = EXCLUDED.role`,
		string(v.ID), string(v.InstitutionalID), v.Name, v.PasswordHash, v.Role,
	)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM voter_participation WHERE voter_id = $1`, string(v.ID)); err != nil {
		return err
	}
	for _, eid := range v.ParticipatedElectionIDs() {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO voter_participation (voter_id, election_id) VALUES ($1, $2)`,
			string(v.ID), string(eid),
		); err != nil {
			return err
		}
	}
	return nil
}
