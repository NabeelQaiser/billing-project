package billitem

import (
	"context"
	"encoding/json"
	"fmt"

	"encore.app/billing/bill"
	"encore.app/billing/util"
)

type service struct {
	repo        Repository
	billService bill.Service
}

func newService(repo Repository, billService bill.Service) *service {
	return &service{
		repo:        repo,
		billService: billService,
	}
}

func (s *service) Create(ctx context.Context, params CreateParams) (res BillItem, err error) {
	existingBill, ok, err := s.billService.Get(ctx, params.BillID)
	if err != nil {
		return
	}
	if !ok {
		err = fmt.Errorf("bill with ID %s not found", params.BillID)
		return
	}

	canMutate, err := existingBill.IsMutable()
	if err != nil {
		return
	}
	if !canMutate {
		err = fmt.Errorf("the status of bill with ID %s is not mutable", params.BillID)
		return
	}

	err = params.BillItem.Validate()
	if err != nil {
		return
	}

	billItem, err := params.BillItem.ToBillItemModel("", params.BillID)
	if err != nil {
		return
	}

	// Validate that the bill item currency matches the parent bill currency
	if billItem.Currency != existingBill.Currency {
		err = fmt.Errorf("bill item currency '%s' does not match parent bill currency '%s'", billItem.Currency, existingBill.Currency)
		return
	}

	res, err = s.repo.Create(ctx, billItem)

	return
}

func (s *service) Get(ctx context.Context, id string) (res BillItem, ok bool, err error) {
	if id == "" {
		err = ErrInvalidID
		return
	}

	res, ok, err = s.repo.Get(ctx, id)

	return
}

func (s *service) Update(ctx context.Context, id string, params ServiceUpdateParams) (res BillItem, err error) {
	existingItem, canMutate, err := s.canMutateBillItem(ctx, id)
	if err != nil {
		return
	}
	if !canMutate {
		err = fmt.Errorf("the status of bill with ID %s is not mutable", existingItem.BillID)
		return
	}

	// Get the parent bill to validate currency
	existingBill, ok, err := s.billService.Get(ctx, existingItem.BillID)
	if err != nil {
		return
	}
	if !ok {
		err = fmt.Errorf("bill with ID %s not found", existingItem.BillID)
		return
	}

	paramsData, err := ResolveBillItemData(existingItem.Format, params.Data)
	if err != nil {
		return
	}

	existingData, err := ResolveEmptyBillItemData(existingItem.Format)
	if err != nil {
		return
	}
	err = existingItem.ParseData(existingData)
	if err != nil {
		return
	}

	err = util.MergeStructs(paramsData, existingData)
	if err != nil {
		return
	}

	err = paramsData.Validate()
	if err != nil {
		return
	}

	// Validate that the updated bill item currency matches the parent bill currency
	if paramsData.GetCurrency() != existingBill.Currency {
		err = fmt.Errorf("bill item currency '%s' does not match parent bill currency '%s'", paramsData.GetCurrency(), existingBill.Currency)
		return
	}

	paramsDataBytes, err := json.Marshal(paramsData)
	if err != nil {
		return
	}

	res, err = s.repo.Update(ctx, id, RepositoryUpdateParams{
		Amount:   func() *float64 { amount := paramsData.GetTotal(); return &amount }(),
		Currency: func() *string { currency := paramsData.GetCurrency(); return &currency }(),
		Data:     paramsDataBytes,
	})

	return
}

func (s *service) Search(ctx context.Context, params SearchParams) (res []BillItem, total int, err error) {
	res, total, err = s.repo.Search(ctx, params)

	return
}

func (s *service) Delete(ctx context.Context, id string) (err error) {
	if id == "" {
		err = ErrInvalidID
		return
	}

	_, canMutate, err := s.canMutateBillItem(ctx, id)
	if err != nil {
		return
	}
	if !canMutate {
		err = fmt.Errorf("the status of bill item with ID %s is not mutable", id)
		return
	}

	err = s.repo.Delete(ctx, id)

	return
}

func (s *service) canMutateBillItem(ctx context.Context, id string) (billItem BillItem, canMutate bool, err error) {
	if id == "" {
		err = ErrInvalidID
		return
	}

	billItem, ok, err := s.Get(ctx, id)
	if err != nil {
		return
	}
	if !ok {
		err = fmt.Errorf("bill item with ID %s not found", id)
		return
	}

	bill, ok, err := s.billService.Get(ctx, billItem.BillID)
	if err != nil {
		return
	}
	if !ok {
		err = fmt.Errorf("bill with ID %s not found", billItem.BillID)
		return
	}

	canMutate, err = bill.IsMutable()

	return
}
