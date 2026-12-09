//go:build windows

package netctl

import "syscall"

// hideWindow keeps netsh from flashing a console window on a GUI build.
func hideWindow() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}
