package rates

import "strings"

func Lookup(currency string) (float64, bool) {
	switch strings.ToUpper(currency) {
	case "USD":
		return 85.40, true
	case "EUR":
		return 95.50, true
	case "CNY":
		return 12.70, true
	case "JPY":
		return 0.54, true
	default:
		return 0, false
	}
}
