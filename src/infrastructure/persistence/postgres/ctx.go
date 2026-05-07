package postgres

import (
	"context"
	"database/sql"
)

type txKey struct{}

// WithTx injeta *sql.Tx no contexto para operações coordenadas.
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// Tx retorna a transação associada ao contexto, se houver.
func Tx(ctx context.Context) (*sql.Tx, bool) {
	t, ok := ctx.Value(txKey{}).(*sql.Tx)
	return t, ok
}

// Conn escolhe *sql.Tx ou *sql.DB.
func Conn(ctx context.Context, db *sql.DB) sqlQuerier {
	if tx, ok := Tx(ctx); ok {
		return tx
	}
	return db
}

type sqlQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
