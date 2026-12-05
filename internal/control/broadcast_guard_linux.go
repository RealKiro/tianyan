//go:build linux

package control

import (
	"fmt"
	"os/exec"
	"sync"
	"syscall"
)

var (
	broadcastGuardMu   sync.Mutex
	broadcastInhibitor *inhibitorProcess
)

type inhibitorProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
}

// SetBroadcastPowerGuard asks systemd-logind to block normal power-off and
// reboot requests while the broadcast is active. Forced hardware power-off
// and privileged overrides remain under OS control.
func SetBroadcastPowerGuard(active bool) error {
	broadcastGuardMu.Lock()
	defer broadcastGuardMu.Unlock()
	if !active {
		if broadcastInhibitor != nil && broadcastInhibitor.cmd.Process != nil {
			select {
			case <-broadcastInhibitor.done:
			default:
				_ = syscall.Kill(-broadcastInhibitor.cmd.Process.Pid, syscall.SIGKILL)
			}
		}
		broadcastInhibitor = nil
		return nil
	}
	if broadcastInhibitor != nil {
		select {
		case <-broadcastInhibitor.done:
			broadcastInhibitor = nil
		default:
			return nil
		}
	}
	cmd := exec.Command("systemd-inhibit", "--what=shutdown", "--mode=block", "--who=TianYan", "--why=Teacher screen broadcast", "sleep", "infinity")
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM, Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("control: start systemd shutdown inhibitor: %w", err)
	}
	proc := &inhibitorProcess{cmd: cmd, done: make(chan struct{})}
	broadcastInhibitor = proc
	go func() {
		_ = cmd.Wait()
		close(proc.done)
	}()
	return nil
}
