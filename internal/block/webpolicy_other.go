//go:build !windows && (!linux || android)

package block

import "fmt"

func setBrowserAllowlist([]string) error {
	return fmt.Errorf("block: website allowlist is currently supported on Windows with Chrome and Edge only")
}

func setBrowserPolicy(mode string, sites []string) error {
	if mode == "white" {
		return setBrowserAllowlist(sites)
	}
	return nil
}

func clearBrowserAllowlist() error { return nil }
