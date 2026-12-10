// Package audio implements the voice-broadcast pipeline using ffmpeg/ffplay
// as external tools. This keeps the core binary cgo-free (so 信创 cross-builds
// stay static) while still delivering real microphone audio on desktop hosts
// that have ffmpeg installed.
//
// Wire format: raw signed 16-bit little-endian mono PCM at 16000 Hz, carried
// in protocol.FrameAudio frames. 20ms of audio = 640 bytes per frame.
package audio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"sync"
)

const (
	SampleRate = 16000
	FrameBytes = 640 // 20ms of mono s16le
)

// Capture runs ffmpeg reading the default microphone and emits PCM frames on
// the returned channel. Call Stop to terminate the process.
type Capture struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	stdout io.ReadCloser
	done   chan struct{}
	once   sync.Once
}

// ErrFFmpegMissing is returned when ffmpeg is not installed.
var ErrFFmpegMissing = errors.New("audio: ffmpeg not found in PATH")

// CaptureAvailable reports whether a microphone capture command is available.
func CaptureAvailable() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

// inputArgs returns the platform-specific ffmpeg input device arguments.
func inputArgs() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{"-f", "dshow", "-i", "audio=default"}
	case "darwin":
		return []string{"-f", "avfoundation", "-i", ":0"}
	default:
		return []string{"-f", "pulse", "-i", "default"}
	}
}

// NewCapture starts capturing. Frames are delivered on the returned channel;
// the channel is closed when Stop is called or the process ends.
func NewCapture() (*Capture, <-chan []byte, error) {
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, nil, ErrFFmpegMissing
	}
	args := append([]string{"-hide_banner", "-loglevel", "error", "-nostdin"}, inputArgs()...)
	args = append(args,
		"-ac", "1", "-ar", fmt.Sprint(SampleRate), "-f", "s16le", "-")
	cmd := exec.Command(path, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	c := &Capture{cmd: cmd, stdout: stdout, done: make(chan struct{})}
	frames := make(chan []byte, 32)
	go func() {
		defer close(frames)
		br := bufio.NewReader(stdout)
		buf := make([]byte, FrameBytes)
		for {
			n, err := io.ReadFull(br, buf)
			if n > 0 {
				frame := append([]byte(nil), buf[:n]...)
				frames <- frame
			}
			if err != nil {
				return
			}
		}
	}()
	return c, frames, nil
}

// Stop terminates the capture process.
func (c *Capture) Stop() {
	c.once.Do(func() {
		close(c.done)
		if c.cmd != nil && c.cmd.Process != nil {
			_ = c.cmd.Process.Kill()
		}
	})
}
