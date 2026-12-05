//go:build (linux && !android) || darwin

package block

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// enforceAppsOnce applies process-name rules to the account running the
// student client. Root-launched clients skip application enforcement rather
// than risk applying a classroom rule to every logged-in account.
func (e *Enforcer) enforceAppsOnce() {
	e.mu.Lock()
	policy, cb, exempt := e.policy, e.OnViolation, e.exempt
	e.mu.Unlock()
	if exempt {
		return
	}
	mode := policy.AppsMode
	if mode == "" {
		mode = policy.Mode
	}
	if mode == "off" || len(policy.Apps) == 0 {
		return
	}
	current, err := user.Current()
	if err != nil || current.Uid == "0" {
		return
	}
	processes := userProcesses(current.Uid)
	if len(processes) == 0 {
		return
	}
	allowed := make(map[string]bool, len(policy.Apps))
	for _, app := range policy.Apps {
		allowed[processName(app)] = true
	}
	self, _ := os.Executable()
	selfName := processName(filepath.Base(self))
	blocked := make(map[string]bool, len(policy.Apps))
	if mode == "black" {
		blocked = allowed
	}
	protected := protectedProcesses()
	for _, process := range processes {
		if process.pid == os.Getpid() || process.name == selfName {
			continue
		}
		terminate := blocked[process.name]
		if mode == "white" {
			terminate = !allowed[process.name] && !protected[process.name]
		}
		if terminate {
			if err := syscall.Kill(process.pid, syscall.SIGTERM); err == nil && cb != nil {
				cb("app", process.name)
			}
		}
	}
}

type userProcess struct {
	pid  int
	name string
}

func userProcesses(uid string) []userProcess {
	out, err := exec.Command("ps", "-u", uid, "-o", "pid=", "-o", "comm=").Output()
	if err != nil {
		return nil
	}
	processes := make([]userProcess, 0, 64)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		separator := strings.IndexAny(line, " \t")
		if separator < 0 {
			continue
		}
		pid, err := strconv.Atoi(line[:separator])
		if err != nil {
			continue
		}
		processes = append(processes, userProcess{pid: pid, name: processName(strings.TrimSpace(line[separator:]))})
	}
	return processes
}

func protectedProcesses() map[string]bool {
	return map[string]bool{
		"systemd": true, "dbus-daemon": true, "gnome-shell": true,
		"gnome-session": true, "gnome-session-binary": true, "plasmashell": true,
		"kwin": true, "kwin_x11": true, "kwin_wayland": true,
		"xfce4-session": true, "xfce4-panel": true, "xfwm4": true,
		"cinnamon": true, "mate-session": true, "mate-panel": true,
		"xorg": true, "xwayland": true, "wayland": true,
		"pipewire": true, "pipewire-pulse": true, "wireplumber": true,
		"pulseaudio": true, "ibus-daemon": true, "fcitx": true, "fcitx5": true,
		"gnome-keyring-daemon": true, "ssh-agent": true, "gpg-agent": true,
		"xdg-desktop-portal": true, "xdg-desktop-portal-gnome": true,
		"xdg-desktop-portal-kde": true, "kded5": true, "kded6": true,
		"kglobalaccel5": true, "kglobalaccel6": true, "kwalletd5": true, "kwalletd6": true,
		"dock": true, "finder": true, "systemuiserver": true,
		"controlcenter": true, "windowserver": true, "loginwindow": true,
	}
}

func processName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.TrimSuffix(name, ".exe")
}
