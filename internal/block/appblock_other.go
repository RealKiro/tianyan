//go:build !windows && !(linux && !android) && !darwin

package block

// Mobile and unsupported targets do not expose a portable process control
// API. They retain policy storage without claiming OS-level app enforcement.
func (e *Enforcer) enforceAppsOnce() {}
