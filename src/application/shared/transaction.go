package shared

import "context"

// TransactionRunner abstrai transação para orquestração (ex.: memória com snapshot/restore).
type TransactionRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
