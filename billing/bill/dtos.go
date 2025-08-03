package bill

import (
	"context"
	"errors"
	"time"

	"encore.app/currency"
)

type PageParams struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type CreateParams struct {
	UserID   string `json:"userId"`
	Currency string `json:"currency"`
}

func (cp *CreateParams) Validate() error {
	if cp.UserID == "" {
		return ErrInvalidUserID
	}

	isValid, err := currency.IsValidCurrency(context.Background(), currency.IsValidCurrencyRequest{
		Currency: cp.Currency,
	})
	if err != nil {
		return err
	}
	if !isValid.IsValid {
		return errors.New("invalid currency")
	}

	return nil
}

type UpdateParams struct {
	Total    *float64    `json:"total,omitempty"`
	Status   string      `json:"status,omitempty"`
	Meta     interface{} `json:"meta,omitempty"`
	ClosedAt *time.Time  `json:"closedAt,omitempty"`
}

func (up *UpdateParams) Validate() (err error) {
	if up.Status != "" {
		_, err = ParseBillStatus(up.Status)
	}

	return
}

type SearchParams struct {
	PageParams
	UserID string `json:"userId,omitempty"`
	Status string `json:"status,omitempty"`
}
