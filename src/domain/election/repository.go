package election

import (
	"context"

	"TCC/src/domain/shared"
)

// Repository persiste o agregado Election (porta driven).
type Repository interface {
	GetByID(ctx context.Context, id shared.ElectionID) (*Election, error)
	List(ctx context.Context) ([]*Election, error)
	Save(ctx context.Context, e *Election) error
}
