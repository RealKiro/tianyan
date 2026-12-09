package netctl

import (
	"net"
	"strings"
	"testing"
)

func TestIsPublic(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
	}{
		{"192.168.1.5", false},
		{"10.1.2.3", false},
		{"172.16.0.9", false},
		{"172.31.255.254", false},
		{"172.32.0.1", true},
		{"127.0.0.1", false},
		{"169.254.3.4", false},
		{"224.0.0.167", false},
		{"8.8.8.8", true},
		{"114.114.114.114", true},
	}
	for _, c := range cases {
		ip := net.ParseIP(c.ip)
		if ip == nil {
			t.Fatalf("bad fixture %q", c.ip)
		}
		if got := isPublic(ip); got != c.want {
			t.Errorf("isPublic(%s) = %v, want %v", c.ip, got, c.want)
		}
	}
}

// TestPublicRangesExcludePrivate verifies the precomputed Windows ranges never
// cover a private address and do cover well-known public ones.
func TestPublicRangesExcludePrivate(t *testing.T) {
	inRange := func(ip net.IP) bool {
		v := ip.To4()
		if v == nil {
			return false
		}
		for _, spec := range publicRanges {
			parts := strings.SplitN(spec, "-", 2)
			if len(parts) != 2 {
				t.Fatalf("malformed range %q", spec)
			}
			lo := net.ParseIP(parts[0]).To4()
			hi := net.ParseIP(parts[1]).To4()
			if lo == nil || hi == nil {
				t.Fatalf("bad range %q", spec)
			}
			if compare(v, lo) >= 0 && compare(v, hi) <= 0 {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		ip   string
		want bool
	}{
		{"10.0.0.1", false},
		{"172.16.5.5", false},
		{"192.168.0.1", false},
		{"127.0.0.1", false},
		{"169.254.1.1", false},
		{"224.0.0.167", false},
		{"9.255.255.255", true},
		{"11.0.0.0", true},
		{"126.255.255.255", true},
		{"128.0.0.0", true},
		{"169.255.0.0", true},
		{"172.32.0.0", true},
		{"192.169.0.0", true},
		{"8.8.8.8", true},
	} {
		ip := net.ParseIP(c.ip)
		if ip == nil {
			t.Fatalf("bad fixture %q", c.ip)
		}
		if got := inRange(ip); got != c.want {
			t.Errorf("inRange(%s) = %v, want %v", c.ip, got, c.want)
		}
	}
}

func TestNormalizeKeep(t *testing.T) {
	got, err := normalizeKeep([]string{"192.168.1.10", "192.168.1.10", "10.0.0.0/8", " "})
	if err != nil {
		t.Fatalf("normalizeKeep: %v", err)
	}
	want := []string{"192.168.1.10/32", "10.0.0.0/8"}
	if len(got) != len(want) {
		t.Fatalf("normalizeKeep = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeKeep[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if _, err := normalizeKeep([]string{"not-an-ip"}); err == nil {
		t.Fatal("expected error for invalid address")
	}
}

func TestSetOnlineRejectsPublicTeacher(t *testing.T) {
	if err := SetOnline(false, []string{"8.8.8.8"}); err == nil {
		t.Fatal("expected error when keeping a public teacher address")
	}
}

func compare(a, b net.IP) int {
	for i := 0; i < 4; i++ {
		switch {
		case a[i] < b[i]:
			return -1
		case a[i] > b[i]:
			return 1
		}
	}
	return 0
}
