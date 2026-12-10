package audio

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"sync"
)

// Playback feeds incoming PCM frames to an ffplay process.
type Playback struct {
	mu    sync.Mutex
	cmd   *exec.Cmd
	stdin io.WriteCloser
	once  sync.Once
}

// PlaybackAvailable reports whether a PCM player is available.
func PlaybackAvailable() bool {
	_, err := exec.LookPath("ffplay")
	return err == nil
}

// NewPlayback starts the player process.
func NewPlayback() (*Playback, error) {
	path, err := exec.LookPath("ffplay")
	if err != nil {
		return nil, ErrFFmpegMissing
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-nodisp", "-autoexit",
		"-f", "s16le", "-ar", fmt.Sprint(SampleRate), "-ac", "1", "-"}
	cmd := exec.Command(path, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &Playback{cmd: cmd, stdin: stdin}, nil
}

// Write queues a PCM frame for playback.
func (p *Playback) Write(frame []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stdin == nil {
		return errors.New("audio: playback closed")
	}
	_, err := p.stdin.Write(frame)
	return err
}

// Close terminates the player process.
func (c *Playback) Close() {
	c.once.Do(func() {
		if c.stdin != nil {
			_ = c.stdin.Close()
			c.stdin = nil
		}
		if c.cmd != nil && c.cmd.Process != nil {
			_ = c.cmd.Process.Kill()
			_ = c.cmd.Wait()
		}
	})
}

// PlayerHint returns the install hint for the current platform.
func PlayerHint() string {
	switch runtime.GOOS {
	case "windows":
		return "请安装 ffmpeg（含 ffplay），加入 PATH"
	case "darwin":
		return "请执行 brew install ffmpeg"
	default:
		return "请执行 sudo apt install ffmpeg"
	}
}
