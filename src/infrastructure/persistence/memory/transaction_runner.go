package memory

import (
	"context"

	appshared "TCC/src/application/shared"
)

// TransactionRunner implementa snapshot/restore sobre repositórios em memória.
type TransactionRunner struct {
	Voters *VoterRepository
	Ledger *VoteLedger
}

var _ appshared.TransactionRunner = (*TransactionRunner)(nil)

// WithinTx executa fn; em caso de erro restaura votos e ledger.
func (r *TransactionRunner) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if r.Voters == nil || r.Ledger == nil {
		return fn(ctx)
	}
	vs := r.Voters.snapshot()
	ls := r.Ledger.snapshot()
	err := fn(ctx)
	if err != nil {
		r.Voters.restore(vs)
		r.Ledger.restore(ls)
	}
	return err
}
