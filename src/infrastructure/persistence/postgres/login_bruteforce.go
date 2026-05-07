package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// LoginBruteforce implementa bloqueio após falhas consecutivas (RF02).
type LoginBruteforce struct {
	DB           *sql.DB
	MaxAttempts  int
	LockDuration time.Duration
}

// IsLocked retorna true se locked_until > agora.
func (s *LoginBruteforce) IsLocked(ctx context.Context, institutionalID, clientIP string) (bool, error) {
	if s == nil || s.DB == nil {
		return false, nil
	}
	var until sql.NullTime
	err := s.DB.QueryRowContext(ctx, `
		SELECT locked_until FROM login_bruteforce
		WHERE institutional_id = $1 AND client_ip = $2
	`, institutionalID, clientIP).Scan(&until)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !until.Valid {
		return false, nil
	}
	return time.Now().Before(until.Time.UTC()), nil
}

// RecordFailure incrementa contador e aplica lock quando atinge o máximo.
func (s *LoginBruteforce) RecordFailure(ctx context.Context, institutionalID, clientIP string) (nowLocked bool, err error) {
	if s == nil || s.DB == nil {
		return false, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	var failed int
	var until sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT failed_count, locked_until FROM login_bruteforce
		WHERE institutional_id = $1 AND client_ip = $2
		FOR UPDATE
	`, institutionalID, clientIP).Scan(&failed, &until)
	rowExists := true
	if errors.Is(err, sql.ErrNoRows) {
		rowExists = false
		failed = 0
		until = sql.NullTime{}
		err = nil
	} else if err != nil {
		return false, err
	}
	if until.Valid && time.Now().Before(until.Time.UTC()) {
		return true, tx.Commit()
	}
	if until.Valid && time.Now().After(until.Time.UTC()) {
		failed = 0
	}

	failed++
	var newUntil sql.NullTime
	if failed >= s.MaxAttempts {
		t := time.Now().UTC().Add(s.LockDuration)
		newUntil = sql.NullTime{Time: t, Valid: true}
	}
	if !rowExists {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO login_bruteforce (institutional_id, client_ip, failed_count, locked_until, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
		`, institutionalID, clientIP, failed, nullableTime(newUntil))
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE login_bruteforce
			SET failed_count = $3, locked_until = $4, updated_at = NOW()
			WHERE institutional_id = $1 AND client_ip = $2
		`, institutionalID, clientIP, failed, nullableTime(newUntil))
	}
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return newUntil.Valid && time.Now().Before(newUntil.Time.UTC()), nil
}

// ClearOnSuccess remove o registro após login bem-sucedido.
func (s *LoginBruteforce) ClearOnSuccess(ctx context.Context, institutionalID, clientIP string) error {
	if s == nil || s.DB == nil {
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM login_bruteforce WHERE institutional_id = $1 AND client_ip = $2
	`, institutionalID, clientIP)
	return err
}

func nullableTime(nt sql.NullTime) any {
	if !nt.Valid {
		return nil
	}
	return nt.Time
}
