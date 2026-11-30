//go:build demo_cycle

package rates

import "example.com/lecture/project/internal/conversion"

var Broken, _ = conversion.ToRubles(10, "USD")
