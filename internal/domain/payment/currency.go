package payment

import "fmt"

type CurrencyConfig struct {
	decimalPlaces int
}

var supportedCurrencies = map[string]CurrencyConfig{
	"USD": {decimalPlaces: 2},
	"EUR": {decimalPlaces: 2},
	"JPY": {decimalPlaces: 0},
}

type Currency struct {
	code string
}

func NewCurrency(code string) (*Currency, error) {
	_, ok := supportedCurrencies[code]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedCurrency, code)
	}

	return &Currency{
		code: code,
	}, nil
}

func (c Currency) Code() string {
	return c.code
}

func (c Currency) DecimalPlaces() int {
	return supportedCurrencies[c.code].decimalPlaces
}
