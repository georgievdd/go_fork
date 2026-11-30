package traffic

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"example.com/lecture/library/pkg/money"
	"example.com/lecture/project/internal/cbr"
	"example.com/lecture/project/internal/conversion"
)

func Convert(w http.ResponseWriter, r *http.Request) {
	amount, err := strconv.ParseFloat(r.URL.Query().Get("amount"), 64)
	if err != nil {
		http.Error(w, "нужна сумма amount", http.StatusBadRequest)
		return
	}
	code := strings.ToUpper(r.URL.Query().Get("currency"))
	source := r.URL.Query().Get("source")
	var rubles float64
	switch source {
	case "", "local":
		rubles, err = conversion.ToRubles(amount, code)
	case "cbr":
		if _, err = conversion.WithRate(amount, 1); err != nil {
			break
		}
		quote, fetchErr := cbr.Fetch(r.Context(), cbr.URL, code)
		if fetchErr != nil {
			http.Error(w, fetchErr.Error(), http.StatusBadGateway)
			return
		}
		rubles, err = conversion.WithRate(amount, quote.Rate)
	default:
		http.Error(w, "источник local или cbr", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "%.2f %s = %s\n", amount, code, money.Format(rubles))
}
