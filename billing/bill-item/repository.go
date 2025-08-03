package billitem

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, params BillItem) (BillItem, error)
	Update(ctx context.Context, id string, params RepositoryUpdateParams) (BillItem, error)
	Get(ctx context.Context, id string) (BillItem, bool, error)
	Search(ctx context.Context, params SearchParams) ([]BillItem, int, error)
	Delete(ctx context.Context, id string) error
}
