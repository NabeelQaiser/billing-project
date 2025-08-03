package billitem

// Billable interface defines the methods required for a billable item.
type Billable interface {
	GetTotal() float64
	GetCurrency() string
	ToBillItemModel(id, billID string) (BillItem, error)
	String() string
	Validate() error
}