package bill

import (
	"errors"
)

var (
	ErrInvalidBillStatus = errors.New("invalid bill status")
	ErrInvalidUserID     = errors.New("invalid user ID")
	ErrInvalidID         = errors.New("invalid ID")
)
