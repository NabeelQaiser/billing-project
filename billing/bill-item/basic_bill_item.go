package billitem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"encore.app/currency"
)

// BasicBillItem represents a simple bill item with basic attributes.
// It implements the Billable interface.
type BasicBillItem struct {
	SKU       string  `json:"sku,omitempty"`
	Name      string  `json:"name,omitempty"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Discount  float64 `json:"discount"`
	Currency  string  `json:"currency,omitempty"`
}

// String returns a string representation of the BasicBillItem.
func (bim *BasicBillItem) String() string {
	if bim == nil {
		return ""
	}

	return "SKU: " +
		bim.SKU +
		", Name: " +
		bim.Name +
		", Quantity: " +
		fmt.Sprintf("%.2f", bim.Quantity) +
		", Unit Price: " +
		fmt.Sprintf("%.2f %s", bim.UnitPrice, bim.Currency) +
		", Discount: " +
		fmt.Sprintf("%.2f %%", bim.Discount) +
		", Total: " +
		fmt.Sprintf("%.2f %s", bim.GetTotal(), bim.Currency) +
		"\n"
}

// GetTotal calculates the total amount for the BasicBillItem after applying the discount.
func (bim *BasicBillItem) GetTotal() float64 {
	if bim == nil {
		return 0
	}
	preDiscountTotal := bim.UnitPrice * bim.Quantity

	return preDiscountTotal - (bim.Discount * preDiscountTotal / 100)
}

// ToBillItemModel converts the BasicBillItem to a BillItem model.
func (bim *BasicBillItem) ToBillItemModel(id, billID string) (BillItem, error) {
	if bim == nil {
		return BillItem{}, nil
	}

	data, err := json.Marshal(bim)
	if err != nil {
		return BillItem{}, err
	}

	return BillItem{
		ID:         id,
		BillID:     billID,
		Amount:     bim.GetTotal(),
		Currency:   bim.Currency,
		RecordedAt: time.Now(),
		Format:     FormatBasic.String(),
		Data:       data,
	}, nil
}

// GetCurrency returns the currency of the BasicBillItem.
func (bim *BasicBillItem) GetCurrency() string {
	if bim == nil {
		return ""
	}
	return bim.Currency
}

// Validate checks if the BasicBillItem has valid data.
func (bim *BasicBillItem) Validate() error {
	if bim == nil {
		return errors.New("basicBillItem: cannot validate nil item")
	}

	if bim.SKU == "" {
		return errors.New("basicBillItem: SKU is required")
	}

	if bim.UnitPrice < 0 {
		return errors.New("basicBillItem: unit price cannot be negative")
	}

	if bim.Discount < 0 || bim.Discount > 100 {
		return errors.New("basicBillItem: discount must be between 0 and 100")
	}

	if bim.Currency == "" {
		return errors.New("basicBillItem: currency is required")
	} else {
		isValidResponse, err := currency.IsValidCurrency(
			context.Background(),
			currency.IsValidCurrencyRequest{Currency: bim.Currency},
		)
		if err != nil {
			return err
		}

		if !isValidResponse.IsValid {
			return fmt.Errorf("basicBillItem: invalid currency %s", bim.Currency)
		}
	}

	return nil
}
