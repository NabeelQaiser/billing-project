package billitem

import "errors"

var (
	ErrInvalidBillItemFormat = errors.New("invalid bill item format")
	ErrInvalidID              = errors.New("invalid ID")
)
