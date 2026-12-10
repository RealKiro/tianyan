//go:build !windows

package display

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMJPEGPush verifies the loopback server pushes the newest JPEG frame to
// a connected browser. It exercises the real HTTP path without launching a
// browser (no OS browser needed).
func TestMJPEGPush(t *testing.T) {
	s := &Session{frameCh: make(chan struct{}, 1), done: make(chan struct{})}
	defer close(s.done)

	mux := http.NewServeMux()
	mux.HandleFunc("/mjpeg", s.serveMJPEG)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	resp, err := http.Get("http://" + ln.Addr().String() + "/mjpeg")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "multipart/x-mixed-replace") {
		t.Fatalf("content-type = %q", ct)
	}

	want := []byte{0xff, 0xd8, 0xff, 0xe0, 0x01, 0x02, 0xff, 0xd9}
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.mu.Lock()
		s.frame = append([]byte(nil), want...)
		s.mu.Unlock()
		select {
		case s.frameCh <- struct{}{}:
		default:
		}
	}()

	br := bufio.NewReader(resp.Body)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		part, err := readMJPEGPart(br)
		if err != nil {
			t.Fatalf("read part: %v", err)
		}
		if bytes.Equal(part, want) {
			return
		}
	}
	t.Fatal("frame did not arrive within deadline")
}

// readMJPEGPart reads one multipart body using its Content-Length header.
func readMJPEGPart(br *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break // end of headers
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			v := strings.TrimSpace(line[len("content-length:"):])
			length, _ = strconv.Atoi(v)
		}
	}
	if length < 0 {
		return nil, io.ErrUnexpectedEOF
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(br, body); err != nil {
		return nil, err
	}
	return body, nil
}

func TestPageHTMLEscaping(t *testing.T) {
	html := pageHTML("<script>alert(1)</script>")
	if strings.Contains(html, "<script>alert") {
		t.Fatalf("title was not escaped: %s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("expected escaped title")
	}
}
