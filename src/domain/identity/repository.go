package identity

import (
	"context"

	"TCC/src/domain/shared"
)

// Repository persiste o agregado VoterAccount (porta driven).
type Repository interface {
	GetByID(ctx context.Context, id shared.VoterID) (*VoterAccount, error)
	GetByInstitutionalID(ctx context.Context, id shared.InstitutionalID) (*VoterAccount, error)
	Save(ctx context.Context, v *VoterAccount) error
}
