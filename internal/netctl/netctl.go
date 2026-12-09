// Package netctl toggles a student machine's internet access while keeping the
// classroom control channel reachable.
//
// Rules match on destination address rather than on a specific adapter, so a
// single rule set covers both wired and wireless links on every supported OS.
// Private IPv4 ranges, multicast (used by LAN discovery) and explicitly kept
// addresses (the teacher host) stay reachable; everything public is blocked.
//
// Applying rules requires administrator/root privileges. Callers must treat
// the returned error as user-facing (it is shown in the teacher console).
package netctl

import (
	"fmt"
	"net"
	"strings"
)

// SetOnline installs (allow=false) or removes (allow=true) the block rules.
// keep lists extra addresses/CIDRs that must stay reachable, normally the
// teacher's address.
func SetOnline(allow bool, keep []string) error {
	parsed, err := normalizeKeep(keep)
	if err != nil {
		return err
	}
	if !allow && len(parsed) > 0 {
		for _, c := range parsed {
			if ip := net.ParseIP(c); ip != nil && ip.To4() != nil && isPublic(ip.To4()) {
				return fmt.Errorf("netctl: 教师地址 %s 属于公网网段，断网后无法保持连接；请把教师机接入同一局域网", c)
			}
		}
	}
	return apply(!allow, parsed)
}

// Blocked reports whether the block rules are currently installed.
func Blocked() bool { return blocked() }

// Supported reports whether this platform can enforce the block at all.
func Supported() bool { return supported() }

// normalizeKeep validates and de-duplicates keep entries. Bare IPs become /32
// CIDRs so both firewall syntaxes accept them.
func normalizeKeep(keep []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(keep))
	for _, raw := range keep {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if strings.Contains(s, "/") {
			if _, _, err := net.ParseCIDR(s); err != nil {
				return nil, fmt.Errorf("netctl: 无效地址 %q: %w", raw, err)
			}
		} else {
			ip := net.ParseIP(s)
			if ip == nil || ip.To4() == nil {
				return nil, fmt.Errorf("netctl: 无效地址 %q", raw)
			}
			s = ip.To4().String() + "/32"
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out, nil
}

// privateRanges are the destination prefixes that stay reachable while the
// student is "offline": RFC1918, loopback, link-local and multicast.
var privateRanges = []string{
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"224.0.0.0/4",
}

// publicRanges is the complement of privateRanges inside 0.0.0.0/0, precomputed
// as inclusive address ranges so Windows' netsh (which has no negation) can
// express the rule directly.
var publicRanges = []string{
	"0.0.0.0-9.255.255.255",
	"11.0.0.0-126.255.255.255",
	"128.0.0.0-169.253.255.255",
	"169.255.0.0-172.15.255.255",
	"172.32.0.0-191.255.255.255",
	"192.0.0.0-192.167.255.255",
	"192.169.0.0-223.255.255.255",
}

// isPublic reports whether ip falls outside every private range.
func isPublic(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	for _, c := range privateRanges {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			continue
		}
		if n.Contains(ip4) {
			return false
		}
	}
	return true
}
