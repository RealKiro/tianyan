//go:build windows || cgo

// Package gui implements the native cross-platform teacher console with Gio.
// It connects to the local teacher HTTP/WebSocket service, so the Web console
// and the native GUI share one backend and one protocol without duplication.
package gui

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Student mirrors internal/teacher.rosterEntry (JSON wire format).
type Student struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IP        string `json:"ip"`
	MAC       string `json:"mac"`
	OS        string `json:"os"`
	User      string `json:"user,omitempty"`
	Group     string `json:"group,omitempty"`
	StudentID string `json:"student_id,omitempty"`
	Online    bool   `json:"online"`
	Muted     bool   `json:"muted"`
	Volume    int    `json:"volume"`
	Blacked   bool   `json:"blacked"`
	Locked    bool   `json:"locked"`
	Demoing   bool   `json:"demoing"`
	Exempt    bool   `json:"exempt"`
	Raising   bool   `json:"raising"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	LastSeen  int64  `json:"last_seen"`
}

// BroadcastReq is a pending student screen-broadcast request.
type BroadcastReq struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DemoInfo is the current broadcast state.
type DemoInfo struct {
	Active     bool   `json:"active"`
	Fullscreen bool   `json:"fullscreen"`
	Source     string `json:"source"`
	SourceName string `json:"source_name"`
}

// Client keeps the shared UI state, fed by the WebSocket connection.
// All fields are guarded by mu; the Gio event loop snapshots them per frame.
type Client struct {
	mu sync.RWMutex

	HTTPAddr string // e.g. ":8080" or "127.0.0.1:8080"
	ws       *websocket.Conn
	sendMu   sync.Mutex

	Students []Student
	Frames   map[string][]byte // student id -> latest thumb jpeg
	Reqs     []BroadcastReq
	Demo     DemoInfo
	Messages []string

	Selected map[string]bool
	Query    string
	Group    string
	SortBy   string
	HideOff  bool
	Zoom     float32

	Status string
	wsUp   bool

	onChange func() // request a redraw when pushed state changes
}

func NewClient(httpAddr string, onChange func()) *Client {
	if strings.HasPrefix(httpAddr, ":") {
		httpAddr = "127.0.0.1" + httpAddr
	}
	return &Client{
		HTTPAddr: httpAddr,
		Frames:   map[string][]byte{},
		Selected: map[string]bool{},
		SortBy:   "name",
		Zoom:     1,
		Status:   "正在连接本地服务…",
		onChange: onChange,
	}
}

// Start blocks on the local service becoming ready, then runs the WS read loop.
func (c *Client) Start(done <-chan struct{}) {
	go func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			// Probe HTTP first so the GUI shows a useful message while the
			// server is still binding its ports.
			resp, err := http.Get("http://" + c.HTTPAddr + "/api/roster")
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					break
				}
			}
			c.setStatus("等待本地教师服务就绪…")
			select {
			case <-done:
				return
			case <-time.After(400 * time.Millisecond):
			}
		}
		c.dialLoop(done)
	}()
}

func (c *Client) dialLoop(done <-chan struct{}) {
	u := url.URL{Scheme: "ws", Host: c.HTTPAddr, Path: "/ws"}
	for {
		select {
		case <-done:
			return
		default:
		}
		conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			c.setStatus("连接失败，重试中…")
			select {
			case <-done:
				return
			case <-time.After(time.Second):
			}
			continue
		}
		c.sendMu.Lock()
		c.ws = conn
		c.sendMu.Unlock()
		c.setStatus("已连接")
		c.setWSUp(true)
		c.read(conn)
		c.setWSUp(false)
		c.setStatus("连接断开，重连中…")
		conn.Close()
		select {
		case <-done:
			return
		case <-time.After(time.Second):
		}
	}
}

func (c *Client) read(conn *websocket.Conn) {
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var m struct {
			Type       string         `json:"type"`
			Students   []Student      `json:"students"`
			ID         string         `json:"id"`
			Mode       string         `json:"mode"`
			JPG        string         `json:"jpg"`
			Active     bool           `json:"active"`
			Fullscreen bool           `json:"fullscreen"`
			Source     string         `json:"source"`
			SourceName string         `json:"source_name"`
			Reqs       []BroadcastReq `json:"reqs"`
			Kind       string         `json:"kind"`
			From       string         `json:"from"`
			Text       string         `json:"text"`
		}
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m.Type {
		case "roster":
			c.mu.Lock()
			c.Students = m.Students
			c.mu.Unlock()
			c.changed()
		case "frame":
			if m.Mode == "thumb" && m.JPG != "" {
				raw, err := base64.StdEncoding.DecodeString(m.JPG)
				if err == nil {
					c.mu.Lock()
					c.Frames[m.ID] = raw
					c.mu.Unlock()
					c.changed()
				}
			}
		case "demo":
			c.mu.Lock()
			c.Demo = DemoInfo{m.Active, m.Fullscreen, m.Source, m.SourceName}
			c.mu.Unlock()
			c.changed()
		case "broadcast_req":
			c.mu.Lock()
			c.Reqs = m.Reqs
			c.mu.Unlock()
			c.changed()
		case "event", "chat":
			text := m.Text
			if m.From != "" {
				text = m.From + ": " + text
			}
			c.mu.Lock()
			c.Messages = append(c.Messages, text)
			if len(c.Messages) > 200 {
				c.Messages = c.Messages[len(c.Messages)-200:]
			}
			c.mu.Unlock()
			c.changed()
		}
	}
}

// Send emits a command frame to the teacher service.
func (c *Client) Send(v any) {
	c.sendMu.Lock()
	conn := c.ws
	c.sendMu.Unlock()
	if conn == nil {
		return
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return
	}
	conn.WriteMessage(websocket.TextMessage, raw)
}

// Command sends a control command to selected students (or all when empty).
func (c *Client) Command(cmd any) {
	ids := c.SelectedIDs()
	c.Send(map[string]any{"type": "cmd", "ids": ids, "cmd": cmd})
	log.Printf("gui: command to %d students: %+v", len(ids), cmd)
}

// SelectedIDs returns the current selection.
func (c *Client) SelectedIDs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := []string{}
	for id, on := range c.Selected {
		if on {
			out = append(out, id)
		}
	}
	return out
}

func (c *Client) setStatus(s string) {
	c.mu.Lock()
	c.Status = s
	c.mu.Unlock()
	c.changed()
}

func (c *Client) setWSUp(up bool) {
	c.mu.Lock()
	c.wsUp = up
	c.mu.Unlock()
	c.changed()
}

func (c *Client) changed() {
	if c.onChange != nil {
		c.onChange()
	}
}

// Snapshot returns a shallow copy of shared state for one frame.
func (c *Client) Snapshot() (students []Student, frames map[string][]byte, reqs []BroadcastReq, demo DemoInfo, msgs []string, status string, up bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	students = append([]Student(nil), c.Students...)
	frames = c.Frames // read-only during frame; replaced wholesale on update
	reqs = append([]BroadcastReq(nil), c.Reqs...)
	demo = c.Demo
	msgs = append([]string(nil), c.Messages...)
	status = c.Status
	up = c.wsUp
	return
}
