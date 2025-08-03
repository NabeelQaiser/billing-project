package billitem

import (
	"encoding/json"
	"time"
)

// BillItem represents the database model for a bill item.
type BillItem struct {
	ID         string          `json:"id"`
	BillID     string          `json:"billId"`
	Amount     float64         `json:"amount"`
	Currency   string          `json:"currency"`
	RecordedAt time.Time       `json:"recordedAt"`
	Format     string          `json:"format,omitempty"`
	Data       json.RawMessage `json:"data,omitempty"`
}

// ParseData unmarshals the Data field of the BillItem into the provided target interface.
func (bi BillItem) ParseData(target interface{}) (err error) {
	if bi.Data == nil {
		return
	}

	return json.Unmarshal(bi.Data, target)
}
