//go:build demo_vet

package conversion

import "fmt"

func vetDemo() {
	fmt.Printf("сумма %d", "сто")
}
