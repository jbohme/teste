package db

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"TCC/src/domain/identity"
)

// EnsureDefaultAdmin cria um administrador se não existir nenhum e as variáveis estiverem definidas.
func EnsureDefaultAdmin(ctx context.Context, db *sql.DB, institutionalID, plainPassword string) error {
	if institutionalID == "" || plainPassword == "" {
		return nil
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM voters WHERE role = $1`, identity.RoleAdmin).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	id := uuid.NewString()
	_, err = db.ExecContext(ctx, `
		INSERT INTO voters (id, institutional_id, name, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)`,
		id, institutionalID, "Administrador", string(hash), identity.RoleAdmin,
	)
	if err != nil {
		return err
	}
	return nil
}
