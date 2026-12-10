//go:build !windows

package display

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Session renders a broadcast/whiteboard JPEG stream in the system browser
// on non-Windows platforms. Windows uses a native Win32 window.
//
// Why a browser: macOS/Linux/信创 student binaries are built with CGO_ENABLED=0
// (static, dependency-free deb packages). Gio's X11/Wayland/EGL backends need
// cgo and are compiled out in that mode, so there is no in-process window
// backend available. A loopback HTTP server feeding an MJPEG <img> works on
// every desktop platform with zero cgo and no runtime dependencies beyond the
// browser the classroom already has.
type Session struct {
	title      string
	fullscreen bool

	mu      sync.Mutex
	frame   []byte
	seq     uint64
	frameCh chan struct{}

	ln      net.Listener
	srv     *http.Server
	done    chan struct{}
	browser *exec.Cmd

	closed    atomic.Bool
	closeOnce sync.Once

	// OnClosed mirrors the Windows field. The browser-based session cannot
	// detect the user closing a tab reliably, so it is not invoked here;
	// teachers stop a broadcast explicitly, which closes the session.
	OnClosed func()
}

// Supported reports whether the platform can show broadcast windows. A
// browser is available on all supported desktop platforms, but a headless
// machine (no DISPLAY/WAYLAND_DISPLAY on Linux) cannot show anything.
func Supported() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// NewSession starts a loopback MJPEG server and opens it in the system
// browser. fullscreen requests a kiosk/--app window where supported.
func NewSession(title string, fullscreen bool) (*Session, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("display: listen: %w", err)
	}
	s := &Session{
		title:      title,
		fullscreen: fullscreen,
		frameCh:    make(chan struct{}, 1),
		ln:         ln,
		done:       make(chan struct{}),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.servePage)
	mux.HandleFunc("/mjpeg", s.serveMJPEG)
	s.srv = &http.Server{Handler: mux}
	go func() {
		_ = s.srv.Serve(ln)
	}()

	url := "http://" + ln.Addr().String() + "/"
	browser, err := openBrowser(url, fullscreen)
	if err != nil {
		_ = s.srv.Close()
		return nil, err
	}
	s.browser = browser
	return s, nil
}

func (s *Session) servePage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(pageHTML(s.title)))
}

func (s *Session) serveMJPEG(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	keepalive := time.NewTicker(2 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-r.Context().Done():
			return
		case <-s.frameCh:
			s.mu.Lock()
			jpg := s.frame
			s.mu.Unlock()
			if len(jpg) == 0 {
				continue
			}
			fmt.Fprintf(w, "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(jpg))
			_, _ = w.Write(jpg)
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprint(w, "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: 0\r\n\r\n")
			flusher.Flush()
		}
	}
}

// Update stores the newest frame and wakes the MJPEG handler. Frames that
// arrive faster than the browser consumes them are coalesced to the latest.
func (s *Session) Update(jpeg []byte) {
	if len(jpeg) == 0 || s.closed.Load() {
		return
	}
	s.mu.Lock()
	s.frame = append(s.frame[:0], jpeg...)
	s.seq++
	s.mu.Unlock()
	select {
	case s.frameCh <- struct{}{}:
	default:
	}
}

// Close shuts down the HTTP server and the browser process. Safe to call
// multiple times.
func (s *Session) Close() {
	s.closeOnce.Do(func() {
		s.closed.Store(true)
		close(s.done)
		if s.srv != nil {
			_ = s.srv.Close()
		}
		if s.browser != nil && s.browser.Process != nil {
			_ = s.browser.Process.Kill()
		}
	})
}

// openBrowser launches a full-screen browser window on the URL. It prefers a
// kiosk-capable Chromium/Firefox when available and falls back to the OS handler.
func openBrowser(url string, fullscreen bool) (*exec.Cmd, error) {
	if runtime.GOOS == "darwin" {
		cmd := exec.Command("open", url)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("display: open browser: %w", err)
		}
		return cmd, nil
	}

	if fullscreen {
		// kiosk/--app gives a chrome-less window; ideal for a classroom screen.
		for _, spec := range []struct {
			bin  string
			args []string
		}{
			{"chromium", []string{"--kiosk", "--noerrdialogs", "--disable-infobars", url}},
			{"chromium-browser", []string{"--kiosk", "--noerrdialogs", "--disable-infobars", url}},
			{"google-chrome", []string{"--kiosk", "--noerrdialogs", "--disable-infobars", url}},
			{"firefox", []string{"--kiosk", url}},
		} {
			if path, err := exec.LookPath(spec.bin); err == nil {
				cmd := exec.Command(path, spec.args...)
				if err := cmd.Start(); err == nil {
					return cmd, nil
				}
			}
		}
	}
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("display: xdg-open: %w (no browser found)", err)
	}
	return cmd, nil
}

func pageHTML(title string) string {
	title = strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;", "\"", "&quot;").Replace(title)
	return `<!doctype html><html><head><meta charset="utf-8"><title>` + title + `</title>
<style>
html,body{margin:0;height:100%;background:#000;overflow:hidden}
img{display:block;width:100vw;height:100vh;object-fit:contain}
</style></head><body>
<img id="v" src="/mjpeg" alt="">
<script>
document.addEventListener('dblclick',function(){
  if(document.documentElement.requestFullscreen) document.documentElement.requestFullscreen();
});
</script></body></html>`
}
