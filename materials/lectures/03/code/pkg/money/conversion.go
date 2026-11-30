package money

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	ErrUnknownCurrency = errors.New("неизвестная валюта")
	ErrNegativeAmount  = errors.New("сумма меньше нуля")
)

type AmountError struct {
	Input string
	Err   error
}

func (e *AmountError) Error() string {
	return fmt.Sprintf("сумма %q: %v", e.Input, e.Err)
}

func (e *AmountError) Unwrap() error {
	return e.Err
}

// Convert переводит введённую сумму в рубли
func Convert(amountText, currencyText string) (float64, error) {
	currency, ok := ParseCurrency(currencyText)
	if !ok {
		return 0, fmt.Errorf("конвертация: %w: %q", ErrUnknownCurrency, currencyText)
	}

	amount, err := strconv.ParseFloat(amountText, 64)
	if err != nil {
		return 0, fmt.Errorf("конвертация %s: %w", currency, &AmountError{Input: amountText, Err: err})
	}
	if amount < 0 {
		return 0, fmt.Errorf("конвертация %s: %w", currency, ErrNegativeAmount)
	}

	rate, ok := RateToRUB(currency)
	if !ok {
		return 0, fmt.Errorf("конвертация: %w: %q", ErrUnknownCurrency, currency)
	}
	return amount * rate, nil
}
