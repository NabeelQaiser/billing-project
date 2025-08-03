package billitem

import (
	"encoding/json"
	"errors"
)

var (
	// billItemResolutionMap maps the Format to a function that returns a Billable item.
	// This is map to function instead of direct Billable instances so that we can avoid the re-use of the same instance across different resolutions.
	billItemResolutionMap = map[Format]func() Billable{
		FormatBasic: func() Billable { return &BasicBillItem{} },
	}
)

// ResolveBillItemData resolves and parses the data into a Billable item based on the provided format.
func ResolveBillItemData(format string, data interface{}) (Billable, error) {
	billable, err := ResolveEmptyBillItemData(format)
	if err != nil {
		return nil, err
	}

	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(dataBytes, billable); err != nil {
		return nil, err
	}

	return billable, nil
}

// ResolveEmptyBillItemData resolves the format and returns an empty Billable item based on the provided format.
func ResolveEmptyBillItemData(format string) (Billable, error) {
	parsedFormat, err := ParseBillItemFormat(format)
	if err != nil {
		return nil, err
	}

	billableProvider, ok := billItemResolutionMap[parsedFormat]
	if !ok {
		return nil, errors.New("unsupported bill item format: " + format)
	}

	return billableProvider(), nil
}
