package voting

import (
	"context"

	"TCC/src/domain/shared"
)

// VoteLedgerPort é a porta driven para o registro imutável (blockchain real ou simulada).
type VoteLedgerPort interface {
	Append(ctx context.Context, commitment BallotCommitment) (recordHash string, err error)
	VerifyChain(ctx context.Context) error
	EntriesForElection(ctx context.Context, electionID shared.ElectionID) ([]BallotCommitment, error)
}
