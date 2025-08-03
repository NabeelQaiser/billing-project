package currency

import (
	"errors"

	"encore.dev/beta/errs"
)

var (
	ErrInvalidCurrency        = errors.New("invalid currency")
	ErrConversionRateNotFound = errors.New("conversion rate not found")
)

var (
	errCodes = map[error]errs.ErrCode{
		ErrInvalidCurrency:        errs.InvalidArgument,
		ErrConversionRateNotFound: errs.Internal,
	}
)

func getErrorCode(err error) errs.ErrCode {
	if err == nil {
		return errs.OK
	}

	if code, exists := errCodes[err]; exists {
		return code
	}

	return errs.Internal
}
