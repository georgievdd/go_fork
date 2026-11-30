//go:build demo_forbidden

package main

import (
	"fmt"

	"example.com/lecture/library/internal/round"
)

func main() {
	fmt.Println(round.Kopecks(12.34))
}
