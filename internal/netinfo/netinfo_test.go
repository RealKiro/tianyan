package netinfo

import (
	"net"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		want Kind
	}{
		{"WLAN", Wireless},
		{"Wi-Fi", Wireless},
		{"无线网络连接", Wireless},
		{"wlan0", Wireless},
		{"wlp2s0", Wireless},
		{"wl0", Wireless},
		{"以太网", Wired},
		{"Ethernet 2", Wired},
		{"eth0", Wired},
		{"enp3s0", Wired},
		{"eno1", Wired},
		{"enx00e04c680001", Wired},
		{"docker0", Other},
		{"VMware Network Adapter VMnet8", Other},
		{"Hyper-V Virtual Ethernet Adapter", Other},
		{"Tailscale", Other},
	}
	for _, c := range cases {
		if got := Classify(c.name); got != c.want {
			t.Errorf("Classify(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestKindLabel(t *testing.T) {
	if KindLabel(Wired) != "有线" || KindLabel(Wireless) != "无线" {
		t.Fatalf("unexpected labels: %q %q", KindLabel(Wired), KindLabel(Wireless))
	}
}

func TestBroadcastAndCIDR(t *testing.T) {
	_, n, err := net.ParseCIDR("192.168.10.37/24")
	if err != nil {
		t.Fatal(err)
	}
	ip := net.ParseIP("192.168.10.37").To4()
	l := Link{IP: ip, Mask: n.Mask, Kind: Wired, Broadcast: broadcastOf(ip, n.Mask)}
	if got := l.Broadcast.String(); got != "192.168.10.255" {
		t.Fatalf("broadcast = %s, want 192.168.10.255", got)
	}
	if got := l.CIDR(); got != "192.168.10.0/24" {
		t.Fatalf("cidr = %s", got)
	}
}

func TestSummaryShape(t *testing.T) {
	s := Summary()
	if s == "" {
		t.Fatal("Summary must never be empty")
	}
	for _, l := range Links() {
		if l.Kind != Wired && l.Kind != Wireless {
			continue // 虚拟网卡不进入摘要
		}
		if !strings.Contains(s, l.IP.String()) {
			t.Fatalf("summary %q missing link %s", s, l.IP)
		}
	}
	if strings.Contains(s, "其他") {
		t.Fatalf("summary must not expose virtual adapters: %q", s)
	}
}
