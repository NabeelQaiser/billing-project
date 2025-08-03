package bill

import (
	"encoding/json"
	"time"
)

// Bill represents a billing record with its ID, total amount, status, and optional metadata.
type Bill struct {
	ID       string          `json:"id"`
	UserID   string          `json:"userId"`
	Total    *float64        `json:"total"`
	Currency string          `json:"currency"`
	Status   string          `json:"status"`
	Meta     json.RawMessage `json:"meta,omitempty"`
	OpenedAt time.Time       `json:"openedAt"`
	ClosedAt *time.Time      `json:"closedAt,omitempty"`
}

// ParseMeta unmarshals the Meta field of the Bill into the provided target interface.
func (b Bill) ParseMeta(target interface{}) (err error) {
	if b.Meta == nil {
		return
	}

	return json.Unmarshal(b.Meta, target)
}

func (b Bill) IsMutable() (bool, error) {
	parsedStatus, err := ParseBillStatus(b.Status)
	if err != nil {
		return false, err
	}

	return parsedStatus.IsMutable(), nil
}
