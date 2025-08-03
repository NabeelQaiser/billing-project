package billitem

// Format represents the format of a bill item.
// It is used to identify the type of bill item (and thus, content of the bill item) being processed.
type Format string

const (
	FormatBasic Format = "BASIC"
)

// String returns the string representation of the BillItemFormat.
func (f Format) String() string {
	return string(f)
}

// ParseBillItemFormat parses a string into a BillItemFormat type, returning an error if the string is not a valid format.
func ParseBillItemFormat(format string) (Format, error) {
	switch format {
	case "BASIC":
		return FormatBasic, nil
	default:
		return "", ErrInvalidBillItemFormat
	}
}
