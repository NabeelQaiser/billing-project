package billitem

import (
	"context"
)

type Service interface {
	Create(ctx context.Context, params CreateParams) (BillItem, error)
	Get(ctx context.Context, id string) (BillItem, bool, error)
	Update(ctx context.Context, id string, params ServiceUpdateParams) (BillItem, error)
	Search(ctx context.Context, params SearchParams) ([]BillItem, int, error)
	Delete(ctx context.Context, id string) error
}
