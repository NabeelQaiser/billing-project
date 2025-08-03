package bill

import (
	"context"
)

type Service interface {
	Create(ctx context.Context, params CreateParams) (Bill, error)
	Get(ctx context.Context, id string) (Bill, bool, error)
	Update(ctx context.Context, id string, params UpdateParams) (Bill, error)
	Search(ctx context.Context, params SearchParams) ([]Bill, int, error)
	Delete(ctx context.Context, id string) error
}
