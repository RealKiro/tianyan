//go:build windows

package netctl

import (
	"fmt"
	"os/exec"
	"strings"
)

const ruleName = "TianYan-NoInternet"

func supported() bool { return true }

// apply installs or removes one outbound firewall rule that blocks every
// public IPv4 destination. Private ranges, multicast and the teacher host stay
// reachable, so the classroom control channel survives the block.
func apply(block bool, keep []string) error {
	// Remove any previous rule first so repeated toggles stay idempotent.
	_ = run("netsh", "advfirewall", "firewall", "delete", "rule", "name="+ruleName)
	if !block {
		return nil
	}
	args := []string{
		"advfirewall", "firewall", "add", "rule",
		"name=" + ruleName,
		"dir=out",
		"action=block",
		"enable=yes",
		"profile=any",
		"remoteip=" + strings.Join(publicRanges, ","),
	}
	if err := run("netsh", args...); err != nil {
		return fmt.Errorf("netctl: 应用防火墙规则失败（需要以管理员身份运行学生端）: %w", err)
	}
	return nil
}

func blocked() bool {
	out, err := exec.Command("netsh", "advfirewall", "firewall", "show", "rule", "name="+ruleName).CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), ruleName)
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = hideWindow()
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%v: %s", err, msg)
	}
	return nil
}
