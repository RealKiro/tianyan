//go:build linux && !android

package block

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type chromiumURLPolicy struct {
	Blocklist []string `json:"URLBlocklist"`
	Allowlist []string `json:"URLAllowlist"`
}

var managedPolicyFiles = []string{
	"/etc/opt/chrome/policies/managed/tianyan-classroom.json",
	"/etc/chromium/policies/managed/tianyan-classroom.json",
	"/etc/opt/edge/policies/managed/tianyan-classroom.json",
}

func setBrowserAllowlist(sites []string) error {
	return setBrowserPolicy("white", sites)
}

func setBrowserPolicy(mode string, sites []string) error {
	policy := chromiumURLPolicy{}
	switch mode {
	case "black":
		policy.Blocklist = browserPatterns(sites)
	case "white":
		policy.Blocklist = []string{"*"}
		policy.Allowlist = browserPatterns(sites)
	case "off":
		return clearBrowserAllowlist()
	default:
		return fmt.Errorf("block: unsupported browser policy mode %q", mode)
	}
	data, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		return err
	}
	for _, path := range managedPolicyFiles {
		if err := backupManagedPolicy(path); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return fmt.Errorf("block: create Chromium policy directory (run as root): %w", err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			return fmt.Errorf("block: write Chromium browser policy (run as root): %w", err)
		}
	}
	return nil
}

func backupManagedPolicy(path string) error {
	backup := path + ".tianyan.bak"
	if _, err := os.Stat(backup); err == nil {
		return nil
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("block: inspect existing browser policy %s: %w", path, err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("block: read existing browser policy %s: %w", path, err)
	}
	if err := os.WriteFile(backup, original, info.Mode().Perm()); err != nil {
		return fmt.Errorf("block: back up existing browser policy %s: %w", path, err)
	}
	return nil
}

func clearBrowserAllowlist() error {
	for _, path := range managedPolicyFiles {
		backup := path + ".tianyan.bak"
		original, err := os.ReadFile(backup)
		if err == nil {
			info, statErr := os.Stat(backup)
			if statErr != nil {
				return statErr
			}
			if err := os.WriteFile(path, original, info.Mode().Perm()); err != nil {
				return fmt.Errorf("block: restore browser policy %s: %w", path, err)
			}
			if err := os.Remove(backup); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		} else if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("block: remove managed browser policy %s: %w", path, err)
		}
	}
	return nil
}
