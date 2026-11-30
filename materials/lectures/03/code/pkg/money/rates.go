package money

import "strings"

type Currency string

const (
	RUB Currency = "RUB"
	USD Currency = "USD"
	EUR Currency = "EUR"
	CNY Currency = "CNY"
)

// ParseCurrency превращает ввод в одну из известных валют
func ParseCurrency(raw string) (Currency, bool) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "RUB":
		return RUB, true
	case "USD":
		return USD, true
	case "EUR":
		return EUR, true
	case "CNY":
		return CNY, true
	default:
		return "", false
	}
}

// RateToRUB возвращает учебный курс валюты
func RateToRUB(currency Currency) (float64, bool) {
	switch currency {
	case RUB:
		return 1, true
	case USD:
		return 90.50, true
	case EUR:
		return 98.25, true
	case CNY:
		return 12.40, true
	default:
		return 0, false
	}
}
