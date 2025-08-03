package bill

import (
	"context"
	"time"
)

type service struct {
	repo Repository
}

func newService(repo Repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) Create(ctx context.Context, params CreateParams) (res Bill, err error) {
	err = params.Validate()
	if err != nil {
		return
	}
	res, err = s.repo.Create(ctx, Bill{
		UserID:   params.UserID,
		Status:   StatusOpen.String(),
		OpenedAt: time.Now(),
		Currency: params.Currency,
	})

	// TODO: trigger the bill workflow here

	return
}

func (s *service) Get(ctx context.Context, id string) (res Bill, ok bool, err error) {
	if id == "" {
		err = ErrInvalidID
		return
	}

	res, ok, err = s.repo.Get(ctx, id)

	return
}

func (s *service) Update(ctx context.Context, id string, params UpdateParams) (res Bill, err error) {
	err = params.Validate()
	if err != nil {
		return
	}

	res, err = s.repo.Update(ctx, id, params)

	return
}

func (s *service) Search(ctx context.Context, params SearchParams) (res []Bill, total int, err error) {
	res, total, err = s.repo.Search(ctx, params)

	return
}

func (s *service) Delete(ctx context.Context, id string) (err error) {
	if id == "" {
		err = ErrInvalidID
		return
	}

	err = s.repo.Delete(ctx, id)

	return
}
