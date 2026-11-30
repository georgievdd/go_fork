//go:build linux && !demo_stub

package platform

import (
	"os"
	"strconv"
)

func Host() string {
	return "linux pid " + strconv.Itoa(os.Getpid())
}
