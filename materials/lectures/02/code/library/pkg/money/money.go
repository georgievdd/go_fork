package money

import (
	"fmt"

	"example.com/lecture/library/internal/round"
)

// Format выводит сумму в рублях с копейками
func Format(rubles float64) string {
	kopecks := round.Kopecks(rubles)
	return fmt.Sprintf("%d.%02d RUB", kopecks/100, kopecks%100)
}
