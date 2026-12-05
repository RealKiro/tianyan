//go:build !linux && !windows

package control

import "fmt"

func SetBroadcastPowerGuard(active bool) error {
	if active {
		return fmt.Errorf("control: power-off inhibition is not supported on this platform")
	}
	return nil
}
