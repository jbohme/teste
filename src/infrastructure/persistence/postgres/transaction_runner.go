package postgres

import (
	"context"
	"database/sql"

	appshared "TCC/src/application/shared"
)

// TransactionRunner executa fn dentro de uma transação SQL.
type TransactionRunner struct {
	DB *sql.DB
}

var _ appshared.TransactionRunner = (*TransactionRunner)(nil)

// WithinTx inicia transação, injeta no contexto e faz commit ou rollback.
func (t *TransactionRunner) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := t.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	ctx2 := WithTx(ctx, tx)
	if err := fn(ctx2); err != nil {
		return err
	}
	return tx.Commit()
}
