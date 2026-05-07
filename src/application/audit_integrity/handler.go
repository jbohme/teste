package audit_integrity

import (
	"context"

	"TCC/src/domain/voting"
)

// Handler expõe verificação de integridade do ledger.
type Handler struct {
	Ledger voting.VoteLedgerPort
}

// Verify executa RF07 sobre a cadeia completa.
func (h *Handler) Verify(ctx context.Context) error {
	return h.Ledger.VerifyChain(ctx)
}
