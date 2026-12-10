//go:build darwin

package control

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// darwinController implements system control via osascript / System Events.
// The student binary is built with CGO_ENABLED=0 (static), so CGEvent via cgo
// is not available. System Events works without cgo but requires the
// Accessibility permission for the student app; the first injected event will
// fail with a clear osascript error if it has not been granted.
type darwinController struct{}

// New returns the macOS controller.
func New() (Controller, error) { return &darwinController{}, nil }

// osa runs an AppleScript fragment.
func osa(script string) error {
	return exec.Command("osascript", "-e", script).Run()
}

func (c *darwinController) ScreenSize() (int, int) {
	out, err := exec.Command("osascript", "-e",
		"tell application \"Finder\" to get bounds of window of desktop").Output()
	if err != nil {
		return 0, 0
	}
	// Format: "0, 0, 1920, 1080"
	parts := strings.Split(strings.TrimSpace(string(out)), ",")
	if len(parts) != 4 {
		return 0, 0
		w, e1 := strconv.Atoi(strings.TrimSpace(parts[2]))
		h, e2 := strconv.Atoi(strings.TrimSpace(parts[3]))
		if e1 != nil || e2 != nil {
			return 0, 0
		}
		return w, h
	}
	return 0, 0
}

// MouseMove positions the pointer via System Events. Coordinates are absolute.
func (c *darwinController) MouseMove(x, y int) error {
	return osa(fmt.Sprintf(
		"tell application \"System Events\" to set position of mouse to {%d, %d}",
		x, y))
}

// MouseButton clicks at the current pointer position. macOS System Events has
// no discrete down/up primitives, so both edges issue a click; remote drag
// gestures degrade to repeated clicks but basic control works.
func (c *darwinController) MouseButton(button string, down bool) error {
	if !down {
		return nil // click fires on the down edge
	}
	switch button {
	case "left":
		return osa("tell application \"System Events\" to click")
	case "right":
		// Control+click is the portable right-click under System Events.
		return osa("tell application \"System Events\" to {control down} click {control up}")
	default:
		return osa("tell application \"System Events\" to click")
	}
}

// macOS virtual key codes used by System Events' "key code" command.
var darwinKeyCodes = map[string]int{
	"return": 36, "enter": 36, "escape": 53, "esc": 53,
	"space": 49, "delete": 51, "backspace": 51, "tab": 48,
	"up": 126, "down": 125, "left": 123, "right": 124,
	"pageup": 116, "pagedown": 121, "home": 115, "end": 119,
}

// MouseScroll scrolls at the pointer. System Events has no wheel primitive;
// Page Up/Down is a usable stand-in for coarse scrolling.
func (c *darwinController) MouseScroll(dy int) error {
	if dy == 0 {
		return nil
	}
	code := darwinKeyCodes["pagedown"]
	if dy < 0 {
		code = darwinKeyCodes["pageup"]
	}
	return osa(fmt.Sprintf("tell application \"System Events\" to key code %d", code))
}

// Key injects a key press. name is a single character or a browser key code
// (Enter/Escape/ArrowUp/...). Only the down edge fires; System Events keys are
// atomic press+release.
func (c *darwinController) Key(key string, down bool) error {
	if !down {
		return nil
	}
	name := strings.ToLower(strings.TrimSpace(key))
	if code, ok := darwinKeyCodes[name]; ok {
		return osa(fmt.Sprintf("tell application \"System Events\" to key code %d", code))
	}
	if strings.HasPrefix(name, "arrow") {
		if code, ok := darwinKeyCodes[strings.TrimPrefix(name, "arrow")]; ok {
			return osa(fmt.Sprintf("tell application \"System Events\" to key code %d", code))
		}
	}
	if name == "" {
		return fmt.Errorf("control: empty key")
	}
	// Literal character (escape quotes so AppleScript stays valid).
	name = strings.ReplaceAll(name, "\\", "\\\\")
	name = strings.ReplaceAll(name, "\"", "\\\"")
	return osa(fmt.Sprintf("tell application \"System Events\" to keystroke \"%s\"", name))
}

func (c *darwinController) SetMute(on bool) error {
	v := "false"
	if on {
		v = "true"
	}
	return exec.Command("osascript", "-e", fmt.Sprintf("set volume output muted %s", v)).Run()
}

func (c *darwinController) Muted() (bool, error) {
	out, err := exec.Command("osascript", "-e", "output muted of (get volume settings)").Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

func (c *darwinController) SetVolume(level int) error {
	return exec.Command("osascript", "-e", fmt.Sprintf("set volume output volume %d", level)).Run()
}

func (c *darwinController) Volume() (int, error) {
	out, err := exec.Command("osascript", "-e", "output volume of (get volume settings)").Output()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}

func (c *darwinController) LockScreen(on bool, text, image, color string) error {
	return fmt.Errorf("control: lock screen not yet implemented on macOS")
}

func (c *darwinController) BlackScreen(on bool, text string) error {
	return c.LockScreen(on, text, "", "")
}

func (c *darwinController) LockInput(on bool) error { return nil }

func (c *darwinController) Open(target string) error {
	return exec.Command("open", target).Start()
}

func (c *darwinController) CloseApp(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("control: empty process name")
	}
	return exec.Command("killall", name).Run()
}

func (c *darwinController) CloseWindow(title string) error {
	return fmt.Errorf("control: close window not yet implemented on macOS")
}

func (c *darwinController) Power(action string, delaySec int, abort bool) error {
	var verb string
	switch action {
	case "shutdown":
		verb = "shut down"
	case "reboot":
		verb = "restart"
	case "logout":
		verb = "log out"
	default:
		return fmt.Errorf("control: unknown power action %q", action)
	}
	return exec.Command("osascript", "-e", fmt.Sprintf("tell application \"System Events\" to %s", verb)).Run()
}

func (c *darwinController) Close() error { return nil }
