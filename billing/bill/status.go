package bill

type Status string

const (
	StatusOpen   Status = "OPEN"
	StatusClosed Status = "CLOSED"
)

// String returns the string representation of the BillStatus.
func (s Status) String() string {
	return string(s)
}

func ParseBillStatus(s string) (Status, error) {
	switch s {
	case "OPEN":
		return StatusOpen, nil
	case "CLOSED":
		return StatusClosed, nil
	default:
		return "", ErrInvalidBillStatus
	}
}

func (s Status) IsMutable() bool {
	return s == StatusOpen
}
