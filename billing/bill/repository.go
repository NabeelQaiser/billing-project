package bill

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, params Bill) (Bill, error)
	Get(ctx context.Context, id string) (Bill, bool, error)
	Search(ctx context.Context, params SearchParams) ([]Bill, int, error)
	Update(ctx context.Context, id string, params UpdateParams) (Bill, error)
	Delete(ctx context.Context, id string) error
}
