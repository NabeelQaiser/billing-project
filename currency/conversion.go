package currency

import (
	"context"

	"encore.dev/beta/errs"
)

// ConversionRequest represents a request to convert an amount from one currency to another.
type ConversionRequest struct {
	Amount float64 `query:"amount" json:"amount"`
	From   string  `query:"from" json:"from"`
	To     string  `query:"to" json:"to"`
}

// ConversionResponse represents the response of a currency conversion operation.
type ConversionResponse struct {
	FromAmount float64 `json:"fromAmount"`
	ToAmount   float64 `json:"toAmount"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Rate       float64 `json:"rate"`
}

// Convert converts an amount from one currency to another using the configured exchange service.
//
//encore:api public method=GET path=/currency/convert
func Convert(ctx context.Context, req ConversionRequest) (res ConversionResponse, err error) {
	res, err = GetExchange().Convert(ctx, req)
	if err != nil {
		err = &errs.Error{Code: getErrorCode(err), Message: err.Error()}
	}

	return
}
