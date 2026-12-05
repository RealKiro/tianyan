package block

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"
)

const (
	blockStart = "# ==== TianYan managed block (do not edit) ===="
	blockEnd   = "# ==== end TianYan block ===="
)

func hostsPath() string {
	if runtime.GOOS == "windows" {
		root := os.Getenv("SystemRoot")
		if root == "" {
			root = `C:\Windows`
		}
		return root + `\System32\drivers\etc\hosts`
	}
	return "/etc/hosts"
}

// applyHosts writes the given sites into the managed hosts block. A nil or
// empty slice removes the managed block. Requires administrator/root.
func applyHosts(sites []string) error {
	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(data)
	if !strings.Contains(content, blockStart) && len(sites) > 0 {
		// Keep a one-time backup of the original file.
		_ = os.WriteFile(path+".tianyan.bak", data, 0644)
	}
	content = stripManagedBlock(content)

	if len(sites) > 0 {
		var b strings.Builder
		b.WriteString(blockStart)
		b.WriteString("\n")
		for _, s := range sites {
			b.WriteString("127.0.0.1 " + s + "\n")
			b.WriteString("127.0.0.1 www." + s + "\n")
		}
		b.WriteString(blockEnd)
		b.WriteString("\n")
		content = strings.TrimRight(content, "\n") + "\n\n" + b.String()
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("block: cannot update hosts (run as admin/root): %w", err)
	}
	return nil
}

// RestoreHosts removes TianYan website rules from hosts and browser policies.
func RestoreHosts() error { return applyWebPolicy("off", nil, false) }

func normalizeSites(sites []string) []string {
	out := make([]string, 0, len(sites))
	seen := map[string]bool{}
	for _, site := range sites {
		site = strings.TrimSpace(strings.ToLower(site))
		site = strings.TrimPrefix(site, "https://")
		site = strings.TrimPrefix(site, "http://")
		site = strings.TrimPrefix(site, "*.")
		if i := strings.IndexAny(site, "/?#"); i >= 0 {
			site = site[:i]
		}
		site = strings.TrimSuffix(site, ".")
		if site == "" || strings.ContainsAny(site, "\\\r\n\t @:") {
			continue
		}
		if net.ParseIP(site) == nil {
			valid := true
			for _, label := range strings.Split(site, ".") {
				if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
					valid = false
					break
				}
				for _, r := range label {
					if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r > 127) {
						valid = false
						break
					}
				}
			}
			if !valid {
				continue
			}
		}
		if !seen[site] {
			seen[site] = true
			out = append(out, site)
		}
	}
	return out
}

func applyWebPolicy(mode string, sites []string, exempt bool) error {
	if exempt {
		mode, sites = "off", nil
	}
	sites = normalizeSites(sites)
	switch mode {
	case "black":
		if err := applyHosts(sites); err != nil {
			return err
		}
		return setBrowserPolicy("black", sites)
	case "white":
		if err := setBrowserAllowlist(sites); err != nil {
			return err
		}
		return applyHosts(nil)
	case "", "off":
		if err := applyHosts(nil); err != nil {
			return err
		}
		return clearBrowserAllowlist()
	default:
		return fmt.Errorf("block: invalid website policy mode %q", mode)
	}
}

func stripManagedBlock(content string) string {
	for {
		i := strings.Index(content, blockStart)
		if i < 0 {
			return content
		}
		j := strings.Index(content, blockEnd)
		if j < 0 {
			return content[:i]
		}
		content = content[:i] + content[j+len(blockEnd):]
	}
}
