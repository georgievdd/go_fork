//go:build !linux && !windows && !demo_stub

package platform

func Host() string {
	return "other stub"
}
