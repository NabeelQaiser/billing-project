package currency

import (
	"context"
	"sync"
)

// Exchange defines the interface for currency conversion services.
type Exchange interface {
	Convert(ctx context.Context, req ConversionRequest) (ConversionResponse, error)
}

var (
	once     sync.Once // ensures that the exchange instance is created only once
	instance Exchange  // singleton instance of Exchange
)

func GetExchange() Exchange {
	once.Do(func() {
		instance = newFixedExchange()
	})

	return instance
}
