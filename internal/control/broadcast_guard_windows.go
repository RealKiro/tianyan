//go:build windows

package control

import (
	"fmt"
	"sync"

	"golang.org/x/sys/windows/registry"
)

const (
	noClosePath     = `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`
	guardBackupPath = `Software\TianYan\BroadcastPowerGuard`
)

var broadcastGuardMu sync.Mutex

// SetBroadcastPowerGuard removes the standard Windows shutdown command while
// a teacher broadcast is active. The prior per-user policy is journaled so a
// later process start can recover it if the student client was terminated.
func SetBroadcastPowerGuard(active bool) error {
	broadcastGuardMu.Lock()
	defer broadcastGuardMu.Unlock()
	if !active {
		return restoreBroadcastPowerGuard()
	}
	if err := restoreBroadcastPowerGuard(); err != nil {
		return err
	}
	policy, _, err := registry.CreateKey(registry.CURRENT_USER, noClosePath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("control: open Windows shutdown policy: %w", err)
	}
	defer policy.Close()

	value, valueType, err := policy.GetIntegerValue("NoClose")
	present := err == nil
	if err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("control: read existing Windows shutdown policy: %w", err)
	}
	if present && valueType != registry.DWORD {
		return fmt.Errorf("control: unsupported prior NoClose registry type %d", valueType)
	}
	backup, _, err := registry.CreateKey(registry.CURRENT_USER, guardBackupPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("control: save Windows shutdown policy: %w", err)
	}
	if present {
		err = backup.SetDWordValue("Present", 1)
		if err == nil {
			err = backup.SetQWordValue("Value", value)
		}
		if err == nil {
			err = backup.SetDWordValue("Type", valueType)
		}
	} else {
		err = backup.SetDWordValue("Present", 0)
	}
	backup.Close()
	if err != nil {
		_ = registry.DeleteKey(registry.CURRENT_USER, guardBackupPath)
		return fmt.Errorf("control: save Windows shutdown policy: %w", err)
	}
	if err := policy.SetDWordValue("NoClose", 1); err != nil {
		_ = restoreBroadcastPowerGuard()
		return fmt.Errorf("control: disable Windows shutdown command: %w", err)
	}
	return nil
}

func restoreBroadcastPowerGuard() error {
	backup, err := registry.OpenKey(registry.CURRENT_USER, guardBackupPath, registry.QUERY_VALUE)
	if err == registry.ErrNotExist {
		return nil
	}
	if err != nil {
		return err
	}
	present, _, err := backup.GetIntegerValue("Present")
	if err != nil {
		backup.Close()
		return err
	}
	var value uint64
	var valueType uint64
	if present != 0 {
		value, _, err = backup.GetIntegerValue("Value")
		if err == nil {
			valueType, _, err = backup.GetIntegerValue("Type")
		}
	}
	backup.Close()
	if err != nil {
		return err
	}
	policy, _, err := registry.CreateKey(registry.CURRENT_USER, noClosePath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	if present == 0 {
		err = policy.DeleteValue("NoClose")
		if err == registry.ErrNotExist {
			err = nil
		}
	} else if uint32(valueType) == registry.DWORD {
		err = policy.SetDWordValue("NoClose", uint32(value))
	} else {
		err = fmt.Errorf("control: unsupported prior NoClose registry type %d", valueType)
	}
	policy.Close()
	if err != nil {
		return err
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, guardBackupPath); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}
