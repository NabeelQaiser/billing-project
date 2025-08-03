package billitem

import (
	"encoding/json"
)

type PageParams struct {
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

type CreateParams struct {
	BillID   string
	BillItem Billable
}

type ServiceUpdateParams struct {
	Data interface{} `json:"data,omitempty"`
}

type RepositoryUpdateParams struct {
	Amount   *float64        `json:"amount,omitempty"`
	Currency *string         `json:"currency,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
}

type SearchParams struct {
	PageParams
	BillID            string   `json:"billId,omitempty"`
	Format            string   `json:"format,omitempty"`
	Currency          string   `json:"currency,omitempty"`
	AmountGreaterThan *float64 `json:"amountGreaterThan,omitempty"`
	AmountLessThan    *float64 `json:"amountLessThan,omitempty"`
}
