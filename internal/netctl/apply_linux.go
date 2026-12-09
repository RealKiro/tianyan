//go:build linux

package netctl

import (
	"fmt"
	"os/exec"
	"strings"
)

const chain = "TIANYAN_NOINET"

func supported() bool {
	_, err := exec.LookPath("iptables")
	return err == nil
}

// apply maintains a dedicated iptables chain that RETURNs for private,
// multicast and kept destinations and DROPs everything else. Because the chain
// matches destinations, it covers wired and wireless adapters alike.
func apply(block bool, keep []string) error {
	if !block {
		for i := 0; i < 4; i++ {
			_ = run("iptables", "-D", "OUTPUT", "-j", chain)
		}
		_ = run("iptables", "-F", chain)
		_ = run("iptables", "-X", chain)
		return nil
	}
	if !supported() {
		return fmt.Errorf("netctl: 未找到 iptables，无法应用联网权限")
	}
	_ = run("iptables", "-N", chain)
	if err := run("iptables", "-F", chain); err != nil {
		return fmt.Errorf("netctl: 初始化规则链失败（需要 root）: %w", err)
	}
	for _, r := range privateRanges {
		if err := run("iptables", "-A", chain, "-d", r, "-j", "RETURN"); err != nil {
			return fmt.Errorf("netctl: 放行局域网 %s 失败: %w", r, err)
		}
	}
	for _, k := range keep {
		if err := run("iptables", "-A", chain, "-d", k, "-j", "RETURN"); err != nil {
			return fmt.Errorf("netctl: 放行教师地址 %s 失败: %w", k, err)
		}
	}
	if err := run("iptables", "-A", chain, "-j", "DROP"); err != nil {
		return fmt.Errorf("netctl: 添加阻断规则失败: %w", err)
	}
	if run("iptables", "-C", "OUTPUT", "-j", chain) != nil {
		if err := run("iptables", "-I", "OUTPUT", "1", "-j", chain); err != nil {
			return fmt.Errorf("netctl: 挂载规则链失败: %w", err)
		}
	}
	return nil
}

func blocked() bool {
	return run("iptables", "-C", "OUTPUT", "-j", chain) == nil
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
