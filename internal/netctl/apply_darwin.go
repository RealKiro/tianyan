//go:build darwin

package netctl

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const pfAnchor = "com.tianyan.net"

func supported() bool {
	_, err := exec.LookPath("pfctl")
	return err == nil
}

// apply loads a pf anchor. Rules use `quick` so the first match wins: private
// ranges and the teacher host pass, then all remaining outbound traffic drops.
func apply(block bool, keep []string) error {
	if !block {
		_ = run("pfctl", "-a", pfAnchor, "-F", "all")
		return nil
	}
	if os.Geteuid() != 0 {
		return fmt.Errorf("netctl: 修改 pf 规则需要 root 权限")
	}
	var b strings.Builder
	for _, r := range privateRanges {
		fmt.Fprintf(&b, "pass out quick to %s\n", r)
	}
	for _, k := range keep {
		fmt.Fprintf(&b, "pass out quick to %s\n", k)
	}
	b.WriteString("block drop out quick all\n")

	f, err := os.CreateTemp("", "tianyan-pf-*.conf")
	if err != nil {
		return fmt.Errorf("netctl: 创建临时规则文件失败: %w", err)
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(b.String()); err != nil {
		f.Close()
		return fmt.Errorf("netctl: 写入规则失败: %w", err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := run("pfctl", "-a", pfAnchor, "-f", f.Name()); err != nil {
		return fmt.Errorf("netctl: 加载 pf 规则失败: %w", err)
	}
	// -E enables pf; it fails harmlessly when pf is already enabled.
	_ = run("pfctl", "-E")
	return nil
}

func blocked() bool {
	out, err := exec.Command("pfctl", "-a", pfAnchor, "-sr").CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "block drop out")
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%v: %s", err, msg)
	}
	return nil
}
