// Package netinfo enumerates the machine's IPv4 links and classifies them as
// wired or wireless.
//
// Classroom teacher machines frequently have both a wired NIC (to the school
// LAN) and a wireless NIC (to a mobile hotspot or staff Wi-Fi). Everything
// that needs a reachable address — multicast discovery, the roster IP shown in
// the UI, the release notes' troubleshooting hints — must therefore consider
// every link instead of assuming a single interface.
package netinfo

import (
	"net"
	"sort"
	"strings"
)

// Kind describes how a link is carried.
type Kind string

const (
	Wired    Kind = "wired"
	Wireless Kind = "wireless"
	Other    Kind = "other"
)

// Link is one IPv4 address bound to a network interface.
type Link struct {
	IfName string // OS interface name, e.g. "以太网", "WLAN", "eth0"
	Kind   Kind
	IP     net.IP
	Mask   net.IPMask
	MAC    string
	Up     bool
	// Broadcast is the subnet-directed broadcast address for this link,
	// computed from IP and mask; nil when the mask is unusable.
	Broadcast net.IP
}

// CIDR returns the link's network in CIDR notation.
func (l Link) CIDR() string {
	if l.IP == nil || l.Mask == nil {
		return ""
	}
	n := &net.IPNet{IP: l.IP.Mask(l.Mask), Mask: l.Mask}
	return n.String()
}

// KindLabel returns the Chinese label for the link kind.
func (l Link) KindLabel() string { return KindLabel(l.Kind) }

// KindLabel returns the Chinese label for a kind.
func KindLabel(k Kind) string {
	switch k {
	case Wired:
		return "有线"
	case Wireless:
		return "无线"
	default:
		return "其他"
	}
}

// Links returns every usable IPv4 link, wired first, then wireless, then other.
// Loopback, down and link-local-only interfaces are skipped.
func Links() []Link {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	out := make([]Link, 0, 4)
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		up := ifi.Flags&net.FlagUp != 0
		if !up {
			continue
		}
		kind := Classify(ifi.Name)
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ipnet *net.IPNet
			switch v := a.(type) {
			case *net.IPNet:
				ipnet = v
			case *net.IPAddr:
				ipnet = &net.IPNet{IP: v.IP, Mask: net.CIDRMask(32, 32)}
			default:
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() {
				continue
			}
			// 169.254/16 是自动配置地址，不能承载课堂流量。
			if ip4.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, Link{
				IfName:    ifi.Name,
				Kind:      kind,
				IP:        ip4,
				Mask:      ipnet.Mask,
				MAC:       ifi.HardwareAddr.String(),
				Up:        up,
				Broadcast: broadcastOf(ip4, ipnet.Mask),
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return kindRank(out[i].Kind) < kindRank(out[j].Kind)
		}
		return out[i].IP.String() < out[j].IP.String()
	})
	return out
}

// Primary returns the most likely classroom link: the first wired link, else
// the first wireless one, else the first link.
func Primary() (Link, bool) {
	links := Links()
	if len(links) == 0 {
		return Link{}, false
	}
	for _, l := range links {
		if l.Kind == Wired {
			return l, true
		}
	}
	return links[0], true
}

// Summary renders a compact status string such as "有线 192.168.1.5 · 无线 10.0.0.8".
// Virtual adapters (VMware/Docker/Hyper-V/VPN) are omitted: they never carry
// classroom traffic and would only confuse the teacher.
func Summary() string {
	links := Links()
	parts := make([]string, 0, len(links))
	for _, l := range links {
		if l.Kind == Wired || l.Kind == Wireless {
			parts = append(parts, l.KindLabel()+" "+l.IP.String())
		}
	}
	if len(parts) == 0 {
		for _, l := range links {
			if !isVirtual(l.IfName) {
				parts = append(parts, l.KindLabel()+" "+l.IP.String())
				break
			}
		}
	}
	if len(parts) == 0 {
		return "无可用网络"
	}
	return strings.Join(parts, " · ")
}

// isVirtual reports adapters that never carry classroom traffic.
func isVirtual(ifName string) bool {
	n := strings.ToLower(ifName)
	for _, p := range []string{
		"vmware", "virtualbox", "vbox", "docker", "br-", "veth",
		"hyper-v", "vethernet", "tailscale", "zerotier", "wireguard",
		"loopback", "npcap", "bluetooth", "teredo", "isatap",
	} {
		if strings.Contains(n, p) {
			return true
		}
	}
	return false
}

// Classify guesses the link kind from an interface name. Windows reports
// "以太网" / "WLAN" / "Wi-Fi", macOS "en0" (usually Wi-Fi) and "en7" (USB
// Ethernet), Linux "eth0" / "enp3s0" vs "wlan0" / "wlp2s0".
func Classify(ifName string) Kind {
	if isVirtual(ifName) {
		return Other
	}
	n := strings.ToLower(ifName)
	switch {
	case strings.Contains(n, "wi-fi"), strings.Contains(n, "wifi"),
		strings.Contains(n, "wlan"), strings.Contains(n, "wireless"),
		strings.Contains(n, "无线"), strings.Contains(n, "wlp"),
		strings.HasPrefix(n, "wl"):
		return Wireless
	case strings.Contains(n, "以太网"), strings.Contains(n, "ethernet"),
		strings.Contains(n, "eth"), strings.Contains(n, "enp"),
		strings.Contains(n, "eno"), strings.Contains(n, "enx"),
		strings.HasPrefix(n, "en"):
		return Wired
	default:
		return Other
	}
}

func kindRank(k Kind) int {
	switch k {
	case Wired:
		return 0
	case Wireless:
		return 1
	default:
		return 2
	}
}

func broadcastOf(ip net.IP, mask net.IPMask) net.IP {
	if len(mask) != 4 {
		return nil
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return nil
	}
	out := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		out[i] = ip4[i] | ^mask[i]
	}
	return out
}
