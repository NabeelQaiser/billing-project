package currency

import "context"

// Currency represents a currency type.
type Currency string

const (
	USD Currency = "USD"
	GEL Currency = "GEL"
)

// String returns the string representation of the Currency.
func (c Currency) String() string {
	return string(c)
}

// ParseCurrency parses a string into a Currency type, returning an error if the string is not a valid currency.
func ParseCurrency(s string) (Currency, error) {
	switch s {
	case "USD":
		return USD, nil
	case "GEL":
		return GEL, nil
	default:
		return "", ErrInvalidCurrency
	}
}

type IsValidCurrencyRequest struct {
	Currency string `query:"currency" json:"currency"`
}

// IsValidCurrencyResponse represents the response of a currency validation operation.
type IsValidCurrencyResponse struct {
	IsValid  bool   `json:"isValid"`
	Currency string `json:"currency"`
}

// IsValidCurrency checks if the provided currency is valid.
//
//encore:api public method=GET path=/currency/validate
func IsValidCurrency(ctx context.Context, req IsValidCurrencyRequest) (IsValidCurrencyResponse, error) {
	_, err := ParseCurrency(req.Currency)
	if err != nil {
		return IsValidCurrencyResponse{
			IsValid:  false,
			Currency: req.Currency,
		}, nil
	}

	return IsValidCurrencyResponse{
		IsValid:  true,
		Currency: req.Currency,
	}, nil
}
