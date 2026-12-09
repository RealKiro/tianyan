//go:build !windows && !linux && !darwin

package netctl

import "fmt"

func supported() bool { return false }

func apply(block bool, keep []string) error {
	if !block {
		return nil
	}
	return fmt.Errorf("netctl: 当前平台不支持联网权限控制")
}

func blocked() bool { return false }
