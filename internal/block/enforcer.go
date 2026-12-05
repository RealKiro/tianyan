// Package block enforces application and website blacklist/whitelist
// policies on the student machine.
package block

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Policy is the application/website blocking policy.
type Policy struct {
	Mode          string   `json:"mode"` // black | white | off
	AppsMode      string   `json:"apps_mode"`
	SitesMode     string   `json:"sites_mode"`
	Apps          []string `json:"apps"`
	Sites         []string `json:"sites"`
	BlockUSBGames bool     `json:"block_usb_games"` // detect games run from removable drives
}

// Enforcer applies the policy. Application enforcement is polled on Windows
// (appblock_windows.go) or the current desktop user's process table
// (appblock_unix.go). Website enforcement uses the system hosts file
// (requires admin/root).
type Enforcer struct {
	mu     sync.Mutex
	policy Policy
	exempt bool

	// OnViolation reports a blocked item (kind: "app" | "usb_game") to the
	// student client so it can notify the teacher.
	OnViolation  func(kind, target string)
	lastUSBCheck time.Time
}

// New returns an Enforcer.
func New() *Enforcer { return &Enforcer{} }

// SetPolicy stores the policy and applies website rules immediately.
func (e *Enforcer) SetPolicy(p Policy) error {
	p.Apps = normalize(p.Apps)
	p.Sites = normalizeSites(p.Sites)
	if len(p.Sites) > 500 {
		return fmt.Errorf("block: at most 500 website domains can be configured")
	}
	if p.AppsMode == "" {
		p.AppsMode = p.Mode
	}
	if p.SitesMode == "" {
		p.SitesMode = p.Mode
	}
	if p.AppsMode == "" {
		p.AppsMode = "off"
	}
	if p.SitesMode == "" {
		p.SitesMode = "off"
	}
	if p.AppsMode != "black" && p.AppsMode != "white" && p.AppsMode != "off" {
		return fmt.Errorf("block: invalid application policy mode %q", p.AppsMode)
	}
	if p.SitesMode != "black" && p.SitesMode != "white" && p.SitesMode != "off" {
		return fmt.Errorf("block: invalid website policy mode %q", p.SitesMode)
	}
	e.mu.Lock()
	e.policy = p
	exempt := e.exempt
	e.mu.Unlock()

	// An exempt student keeps its stored policy but website rules stay
	// released until the exemption is lifted.
	return applyWebPolicy(p.SitesMode, p.Sites, exempt)
}

// UpdateApps replaces only the application rules, preserving the web policy.
func (e *Enforcer) UpdateApps(mode string, apps []string, blockUSBGames bool) error {
	if mode != "black" && mode != "white" && mode != "off" {
		return fmt.Errorf("block: invalid application policy mode %q", mode)
	}
	if mode != "off" && runtime.GOOS != "windows" && runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return fmt.Errorf("block: application rules are not supported on %s", runtime.GOOS)
	}
	e.mu.Lock()
	e.policy.AppsMode = mode
	e.policy.Apps = normalize(apps)
	e.policy.BlockUSBGames = blockUSBGames
	e.mu.Unlock()
	return nil
}

// SetExempt pauses/resumes enforcement for this individual student — used
// to reward students who finished their work with free app/web access. The
// policy itself is kept; hosts rules are released while exempt and
// re-applied when the exemption is lifted.
func (e *Enforcer) SetExempt(on bool) error {
	e.mu.Lock()
	if e.exempt == on {
		e.mu.Unlock()
		return nil
	}
	e.exempt = on
	policy := e.policy
	e.mu.Unlock()

	// Keep the in-memory exemption even when updating the system hosts file
	// fails. App enforcement can still be paused, and callers receive the
	// website-policy error so they can report the partial application.
	return applyWebPolicy(policy.SitesMode, policy.Sites, on)
}

// UpdateSites replaces only the website rules, preserving application rules.
func (e *Enforcer) UpdateSites(mode string, sites []string) error {
	if mode != "black" && mode != "white" && mode != "off" {
		return fmt.Errorf("block: invalid website policy mode %q", mode)
	}
	sites = normalizeSites(sites)
	if len(sites) > 500 {
		return fmt.Errorf("block: at most 500 website domains can be configured")
	}
	e.mu.Lock()
	e.policy.SitesMode = mode
	e.policy.Sites = sites
	exempt := e.exempt
	e.mu.Unlock()
	return applyWebPolicy(mode, sites, exempt)
}

// Exempt reports whether enforcement is currently paused for this student.
func (e *Enforcer) Exempt() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.exempt
}

// Policy returns the current policy.
func (e *Enforcer) Policy() Policy {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.policy
}

// AppLoop periodically terminates blacklisted applications until stop closes.
func (e *Enforcer) AppLoop(stop <-chan struct{}, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			e.enforceAppsOnce()
		}
	}
}

func normalize(items []string) []string {
	out := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		it = strings.ToLower(strings.TrimSpace(it))
		if it == "" || seen[it] {
			continue
		}
		seen[it] = true
		out = append(out, it)
	}
	return out
}
