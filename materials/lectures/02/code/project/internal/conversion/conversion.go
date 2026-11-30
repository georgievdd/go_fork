package conversion

import (
	"fmt"
	"math"

	"example.com/lecture/project/internal/rates"
)

func ToRubles(amount float64, currency string) (float64, error) {
	rate, ok := rates.Lookup(currency)
	if !ok {
		return 0, fmt.Errorf("неизвестная валюта %s", currency)
	}
	return WithRate(amount, rate)
}

func WithRate(amount, rate float64) (float64, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, fmt.Errorf("сумма должна быть положительным числом")
	}
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return 0, fmt.Errorf("некорректный курс")
	}
	return amount * rate, nil
}
