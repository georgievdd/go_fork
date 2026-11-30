package round

import "math"

func Kopecks(rubles float64) int64 {
	return int64(math.Round(rubles * 100))
}
