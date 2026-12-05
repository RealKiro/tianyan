//go:build windows

package block

import (
	"encoding/json"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

type browserPolicy struct {
	name string
	root string
}

var managedBrowsers = []browserPolicy{
	{name: "Chrome", root: `SOFTWARE\Policies\Google\Chrome`},
	{name: "Edge", root: `SOFTWARE\Policies\Microsoft\Edge`},
}

const browserPolicyBackup = `SOFTWARE\TianYan\BrowserPolicyBackup`

type policyEntry struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type policySnapshot struct {
	Exists  bool          `json:"exists"`
	Entries []policyEntry `json:"entries"`
}

func setBrowserAllowlist(sites []string) error {
	return setBrowserPolicy("white", sites)
}

func setBrowserPolicy(mode string, sites []string) error {
	if err := backupBrowserPolicies(); err != nil {
		return err
	}
	blocked := []string{"*"}
	allowed := browserPatterns(sites)
	if mode == "black" {
		blocked = allowed
		allowed = nil
	}
	for _, browser := range managedBrowsers {
		if err := writePolicyList(browser.root+`\URLBlocklist`, blocked); err != nil {
			return fmt.Errorf("block: set %s URLBlocklist: %w", browser.name, err)
		}
		if err := writePolicyList(browser.root+`\URLAllowlist`, allowed); err != nil {
			return fmt.Errorf("block: set %s URLAllowlist: %w", browser.name, err)
		}
	}
	return nil
}

func browserPatterns(sites []string) []string {
	patterns := make([]string, 0, len(sites)*2)
	for _, site := range sites {
		patterns = append(patterns, "*://"+site+"/*", "*://*."+site+"/*")
	}
	return patterns
}

func backupBrowserPolicies() error {
	backup, _, err := registry.CreateKey(registry.LOCAL_MACHINE, browserPolicyBackup, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("block: create browser policy backup (run as administrator): %w", err)
	}
	if _, _, err := backup.GetDWordValue("Complete"); err == nil {
		backup.Close()
		return nil
	}
	for _, browser := range managedBrowsers {
		for _, name := range []string{"URLBlocklist", "URLAllowlist"} {
			snapshot, err := readPolicyList(browser.root + `\` + name)
			if err != nil {
				backup.Close()
				return err
			}
			data, _ := json.Marshal(snapshot)
			if err := backup.SetStringValue(browser.name+name, string(data)); err != nil {
				backup.Close()
				return fmt.Errorf("block: save existing %s policy: %w", browser.name, err)
			}
		}
	}
	err = backup.SetDWordValue("Complete", 1)
	backup.Close()
	if err != nil {
		return fmt.Errorf("block: finish browser policy backup: %w", err)
	}
	return nil
}

func readPolicyList(path string) (policySnapshot, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if err == registry.ErrNotExist {
		return policySnapshot{}, nil
	}
	if err != nil {
		return policySnapshot{}, fmt.Errorf("block: read existing browser policy %s: %w", path, err)
	}
	defer key.Close()
	names, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return policySnapshot{}, err
	}
	snapshot := policySnapshot{Exists: true, Entries: make([]policyEntry, 0, len(names))}
	for _, name := range names {
		entry, err := registry.OpenKey(registry.LOCAL_MACHINE, path+`\`+name, registry.QUERY_VALUE)
		if err != nil {
			return policySnapshot{}, err
		}
		value, _, err := entry.GetStringValue("")
		entry.Close()
		if err != nil {
			return policySnapshot{}, fmt.Errorf("block: read existing browser policy entry %s\\%s: %w", path, name, err)
		}
		snapshot.Entries = append(snapshot.Entries, policyEntry{Name: name, Value: value})
	}
	return snapshot, nil
}

func writePolicyList(path string, values []string) error {
	if err := deletePolicyList(path); err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE|registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return err
	}
	defer key.Close()
	for i, value := range values {
		entry, _, err := registry.CreateKey(registry.LOCAL_MACHINE, fmt.Sprintf(`%s\%d`, path, i+1), registry.SET_VALUE)
		if err != nil {
			return err
		}
		err = entry.SetStringValue("", value)
		entry.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func deletePolicyList(path string) error {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
	if err == registry.ErrNotExist {
		return nil
	}
	if err != nil {
		return err
	}
	names, err := key.ReadSubKeyNames(-1)
	key.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := registry.DeleteKey(registry.LOCAL_MACHINE, path+`\`+name); err != nil && err != registry.ErrNotExist {
			return err
		}
	}
	return registry.DeleteKey(registry.LOCAL_MACHINE, path)
}

func clearBrowserAllowlist() error {
	backup, err := registry.OpenKey(registry.LOCAL_MACHINE, browserPolicyBackup, registry.QUERY_VALUE|registry.SET_VALUE)
	if err == registry.ErrNotExist {
		return nil
	}
	if err != nil {
		return fmt.Errorf("block: open browser policy backup: %w", err)
	}
	if _, _, err := backup.GetDWordValue("Complete"); err != nil {
		backup.Close()
		return nil
	}
	for _, browser := range managedBrowsers {
		for _, name := range []string{"URLBlocklist", "URLAllowlist"} {
			data, _, err := backup.GetStringValue(browser.name + name)
			if err != nil {
				backup.Close()
				return fmt.Errorf("block: load saved %s policy: %w", browser.name, err)
			}
			var snapshot policySnapshot
			if err := json.Unmarshal([]byte(data), &snapshot); err != nil {
				backup.Close()
				return err
			}
			path := browser.root + `\` + name
			if err := deletePolicyList(path); err != nil {
				backup.Close()
				return fmt.Errorf("block: clear managed %s policy: %w", browser.name, err)
			}
			if snapshot.Exists {
				if err := writePolicyListWithNames(path, snapshot.Entries); err != nil {
					backup.Close()
					return fmt.Errorf("block: restore %s policy: %w", browser.name, err)
				}
			}
		}
	}
	backup.Close()
	backup, err = registry.OpenKey(registry.LOCAL_MACHINE, browserPolicyBackup, registry.SET_VALUE)
	if err != nil {
		return err
	}
	for _, browser := range managedBrowsers {
		for _, name := range []string{"URLBlocklist", "URLAllowlist"} {
			_ = backup.DeleteValue(browser.name + name)
		}
	}
	_ = backup.DeleteValue("Complete")
	backup.Close()
	if err := registry.DeleteKey(registry.LOCAL_MACHINE, browserPolicyBackup); err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("block: remove browser policy backup: %w", err)
	}
	return nil
}

func writePolicyListWithNames(path string, entries []policyEntry) error {
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE|registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return err
	}
	key.Close()
	for _, item := range entries {
		entry, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path+`\`+item.Name, registry.SET_VALUE)
		if err != nil {
			return err
		}
		err = entry.SetStringValue("", item.Value)
		entry.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
