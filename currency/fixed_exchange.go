package currency

import (
	"context"
)

type fixedExchange struct {
	ratesMap map[Currency]map[Currency]float64
}

func newFixedExchange() *fixedExchange {
	return &fixedExchange{
		ratesMap: map[Currency]map[Currency]float64{
			USD: {
				GEL: 2.7,
			},
			GEL: {
				USD: 0.37037,
			},
		},
	}
}

// Convert converts an amount from one currency to another using fixed exchange rates based on the predefined rates map.
func (fe *fixedExchange) Convert(ctx context.Context, req ConversionRequest) (res ConversionResponse, err error) {
	if req.From == req.To {
		return ConversionResponse{
			FromAmount: req.Amount,
			ToAmount:   req.Amount,
			From:       req.From,
			To:         req.To,
			Rate:       1.0,
		}, nil
	}
	
	fromCurrency, err := ParseCurrency(req.From)
	if err != nil {
		return
	}
	toCurrency, err := ParseCurrency(req.To)
	if err != nil {
		return
	}

	rate, exists := fe.ratesMap[fromCurrency][toCurrency]
	if !exists {
		err = ErrConversionRateNotFound

		return
	}

	toAmount := req.Amount * rate
	res = ConversionResponse{
		FromAmount: req.Amount,
		ToAmount:   toAmount,
		From:       req.From,
		To:         req.To,
		Rate:       rate,
	}

	return
}
