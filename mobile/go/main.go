// 天眼电子教室 · 移动端（Android / iOS）
//
// 同一个二进制承载两个角色：
//
//	student  连接教师端 :5555，举手 / 消息 / 请求广播，并响应锁屏、演示、静音
//	teacher  监听 :5555，接管名册、锁屏、消息、演示广播
//
// 帧格式与 internal/protocol 完全一致（1 字节类型 + 4 字节大端长度 + JSON），
// 所以移动端可以直接接入桌面教师端 / 学生端，不需要任何网关。
// 移动端为 gogio 单独构建而独立成模块，故不 import internal/protocol；
// 协议如有改动，请同步修改 internal/protocol/protocol.go。
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type C = layout.Context
type D = layout.Dimensions

const (
	frameJSON byte = 0x01

	defaultPort = "5555"
	maxLogLines = 40
	maxFrame    = 128 << 20

	defaultRole = "student"
)

// Message 与 protocol.Message 对应。
type Message struct {
	ID   string          `json:"id,omitempty"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

func newMessage(typ string, data any) Message {
	raw, _ := json.Marshal(data)
	return Message{Type: typ, Data: raw}
}

func writeMessage(w io.Writer, m Message) error {
	payload, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if len(payload) > maxFrame {
		return errors.New("frame too large")
	}
	hdr := [5]byte{frameJSON}
	binary.BigEndian.PutUint32(hdr[1:], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}

func readMessage(r io.Reader) (Message, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return Message{}, err
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if n > maxFrame {
		return Message{}, errors.New("frame too large")
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return Message{}, err
	}
	if hdr[0] != frameJSON {
		return Message{}, fmt.Errorf("unsupported frame type %d", hdr[0])
	}
	var m Message
	if err := json.Unmarshal(payload, &m); err != nil {
		return Message{}, err
	}
	return m, nil
}

// authToken 与 internal/auth 的 HMAC 算法保持一致。
func authToken(key, nonce string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("tianyan-auth:" + nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

func newNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func localIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "0.0.0.0"
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return "0.0.0.0"
}

func hostOnly(addr string) string {
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	return addr
}

// ---------------------------------------------------------------- 状态容器

type logRing struct {
	mu    sync.Mutex
	lines []string
}

func (l *logRing) add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
	if len(l.lines) > maxLogLines {
		l.lines = l.lines[len(l.lines)-maxLogLines:]
	}
}

func (l *logRing) entries() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.lines))
	copy(out, l.lines)
	return out
}

type studentState struct {
	logs    logRing
	mu      sync.Mutex
	conn    net.Conn
	status  string
	authKey string
	locked  bool
	text    string
	demo    bool
}

func (s *studentState) setStatus(text string) {
	s.mu.Lock()
	s.status = text
	s.mu.Unlock()
}

// view 返回 UI 需要的快照。
func (s *studentState) view() (status string, locked bool, text string, demo bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status, s.locked, s.text, s.demo
}

func (s *studentState) currentConn() net.Conn {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn
}

func (s *studentState) connect(host, name, authKey string) {
	if host == "" {
		s.setStatus("请先填写教师端 IP")
		return
	}
	addr := host
	if _, _, err := net.SplitHostPort(host); err != nil {
		addr = net.JoinHostPort(host, defaultPort)
	}
	conn, err := net.DialTimeout("tcp", addr, 8*time.Second)
	if err != nil {
		s.setStatus("连接失败：" + err.Error())
		s.logs.add("连接 %s 失败：%v", addr, err)
		return
	}
	s.mu.Lock()
	s.conn = conn
	s.authKey = authKey
	s.locked = false
	s.demo = false
	s.mu.Unlock()
	s.setStatus("已连接 " + addr)
	s.logs.add("已连接 %s", addr)

	if err := writeMessage(conn, newMessage("hello", map[string]any{
		"name":     name,
		"hostname": name,
		"os":       runtime.GOOS,
		"version":  "mobile",
		"width":    0,
		"height":   0,
	})); err != nil {
		s.setStatus("握手失败：" + err.Error())
		_ = conn.Close()
		return
	}
	if authKey != "" {
		_ = writeMessage(conn, newMessage("auth_challenge", map[string]any{"nonce": newNonce()}))
	}

	for {
		m, err := readMessage(conn)
		if err != nil {
			s.setStatus("连接已断开")
			s.logs.add("连接断开：%v", err)
			s.mu.Lock()
			s.conn = nil
			s.locked = false
			s.demo = false
			s.mu.Unlock()
			_ = conn.Close()
			return
		}
		s.handle(m)
	}
}

func (s *studentState) handle(m Message) {
	s.mu.Lock()
	authKey := s.authKey
	s.mu.Unlock()

	switch m.Type {
	case "auth_challenge":
		var a struct {
			Nonce string `json:"nonce"`
		}
		_ = json.Unmarshal(m.Data, &a)
		if authKey != "" {
			if conn := s.currentConn(); conn != nil {
				_ = writeMessage(conn, newMessage("auth_response", map[string]any{
					"token": authToken(authKey, a.Nonce),
				}))
			}
			s.logs.add("已响应教师端身份校验")
		}

	case "lockscreen":
		var v struct {
			On   bool   `json:"on"`
			Text string `json:"text"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.mu.Lock()
		s.locked = v.On
		s.text = v.Text
		s.mu.Unlock()
		s.logs.add("锁屏：%v %s", v.On, v.Text)

	case "demo":
		var v struct {
			On bool `json:"on"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.mu.Lock()
		s.demo = v.On
		s.mu.Unlock()
		s.logs.add("演示广播：%v", v.On)

	case "chat":
		var v struct {
			Text string `json:"text"`
			From string `json:"from"`
		}
		_ = json.Unmarshal(m.Data, &v)
		from := v.From
		if from == "" {
			from = "教师"
		}
		s.logs.add("[%s] %s", from, v.Text)

	case "mute":
		var v struct {
			On bool `json:"on"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.logs.add("静音：%v", v.On)

	case "volume":
		var v struct {
			Value int `json:"value"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.logs.add("音量：%d", v.Value)

	case "black":
		var v struct {
			On bool `json:"on"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.logs.add("黑屏：%v", v.On)

	case "power":
		var v struct {
			Action string `json:"action"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.logs.add("电源指令：%s", v.Action)

	case "net":
		var v struct {
			Allow bool `json:"allow"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.logs.add("联网策略 allow=%v", v.Allow)
	}
}

func (s *studentState) send(typ string, data any) {
	conn := s.currentConn()
	if conn == nil {
		s.logs.add("未连接，忽略 %s", typ)
		return
	}
	if err := writeMessage(conn, newMessage(typ, data)); err != nil {
		s.logs.add("发送 %s 失败：%v", typ, err)
	}
}

// peer 是一个在线学生连接。
type peer struct {
	mu      sync.Mutex
	conn    net.Conn
	name    string
	ip      string
	osName  string
	version string
	raised  bool
}

func (p *peer) label() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	mark := ""
	if p.raised {
		mark = " 举手"
	}
	return fmt.Sprintf("%s · %s · %s%s", p.name, p.ip, p.osName, mark)
}

type teacherState struct {
	logs    logRing
	mu      sync.Mutex
	ln      net.Listener
	peers   map[*peer]struct{}
	status  string
	authKey string
}

func (t *teacherState) setStatus(text string) {
	t.mu.Lock()
	t.status = text
	t.mu.Unlock()
}

func (t *teacherState) start(port string) {
	t.mu.Lock()
	if t.peers == nil {
		t.peers = map[*peer]struct{}{}
	}
	t.mu.Unlock()

	addr := ":" + port
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.setStatus("监听失败：" + err.Error())
		t.logs.add("监听 %s 失败：%v", addr, err)
		return
	}
	t.mu.Lock()
	t.ln = ln
	t.mu.Unlock()
	t.setStatus(fmt.Sprintf("监听 %s（本机 %s）", addr, localIP()))
	t.logs.add("教师端已启动，端口 %s", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		p := &peer{
			conn: conn,
			name: hostOnly(conn.RemoteAddr().String()),
			ip:   hostOnly(conn.RemoteAddr().String()),
		}
		t.mu.Lock()
		t.peers[p] = struct{}{}
		t.mu.Unlock()
		go t.serve(p)
	}
}

func (t *teacherState) serve(p *peer) {
	defer t.drop(p)
	for {
		m, err := readMessage(p.conn)
		if err != nil {
			t.logs.add("%s 断开", p.label())
			return
		}
		switch m.Type {
		case "hello":
			var h struct {
				Name    string `json:"name"`
				OS      string `json:"os"`
				Version string `json:"version"`
			}
			_ = json.Unmarshal(m.Data, &h)
			p.mu.Lock()
			if h.Name != "" {
				p.name = h.Name
			}
			p.osName = h.OS
			p.version = h.Version
			p.mu.Unlock()
			t.logs.add("学生上线：%s", p.label())
			t.refreshStatus()

		case "auth_challenge":
			var a struct {
				Nonce string `json:"nonce"`
			}
			_ = json.Unmarshal(m.Data, &a)
			t.mu.Lock()
			key := t.authKey
			t.mu.Unlock()
			if key != "" {
				_ = writeMessage(p.conn, newMessage("auth_response", map[string]any{
					"token": authToken(key, a.Nonce),
				}))
			}

		case "raise_hand":
			var v struct {
				On bool `json:"on"`
			}
			_ = json.Unmarshal(m.Data, &v)
			p.mu.Lock()
			p.raised = v.On
			p.mu.Unlock()
			t.logs.add("%s 举手", p.label())

		case "chat":
			var v struct {
				Text string `json:"text"`
			}
			_ = json.Unmarshal(m.Data, &v)
			t.logs.add("[%s] %s", p.label(), v.Text)

		case "broadcast_result":
			var v struct {
				OK bool `json:"ok"`
			}
			_ = json.Unmarshal(m.Data, &v)
			t.logs.add("%s 广播回复 ok=%v", p.label(), v.OK)
		}
	}
}

func (t *teacherState) drop(p *peer) {
	_ = p.conn.Close()
	t.mu.Lock()
	delete(t.peers, p)
	t.mu.Unlock()
	t.refreshStatus()
}

func (t *teacherState) refreshStatus() {
	t.mu.Lock()
	n := len(t.peers)
	t.mu.Unlock()
	t.setStatus(fmt.Sprintf("在线学生 %d 人", n))
}

func (t *teacherState) broadcast(typ string, data any) {
	t.mu.Lock()
	peers := make([]*peer, 0, len(t.peers))
	for p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()

	msg := newMessage(typ, data)
	sent := 0
	for _, p := range peers {
		if err := writeMessage(p.conn, msg); err == nil {
			sent++
		}
	}
	t.logs.add("下发 %s 给 %d 人", typ, sent)
}

func (t *teacherState) view() (status string, count int, rows []string) {
	t.mu.Lock()
	status = t.status
	peers := make([]*peer, 0, len(t.peers))
	for p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()
	for _, p := range peers {
		rows = append(rows, p.label())
	}
	return status, len(peers), rows
}

// ---------------------------------------------------------------- 入口

func main() {
	role := flag.String("role", defaultRole, "student 或 teacher")
	port := flag.String("port", defaultPort, "教师端监听端口 / 学生端连接端口")
	ip := flag.String("ip", "", "学生端默认教师 IP")
	name := flag.String("name", "", "学生端默认名称")
	key := flag.String("key", "", "共享密钥（可选，与桌面端一致）")
	flag.Parse()

	go func() {
		w := new(app.Window)
		w.Option(app.Title("天眼电子教室 · " + roleLabel(*role)))
		if err := run(w, *role, *port, *ip, *name, *key); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	app.Main()
}

func roleLabel(role string) string {
	if role == "teacher" {
		return "教师端"
	}
	return "学生端"
}

func run(w *app.Window, role, port, defIP, defName, key string) error {
	th := material.NewTheme()
	var ops op.Ops
	if role == "teacher" {
		return runTeacher(w, th, &ops, port, key)
	}
	return runStudent(w, th, &ops, defIP, defName, key)
}

func runTeacher(w *app.Window, th *material.Theme, ops *op.Ops, port, key string) error {
	st := &teacherState{authKey: key, status: "未启动"}
	go st.start(port)

	var (
		lockBtn      widget.Clickable
		unlockBtn    widget.Clickable
		chatBtn      widget.Clickable
		demoBtn      widget.Clickable
		chatEditor   widget.Editor
		rosterScroll widget.List
		logScroll    widget.List
	)
	chatEditor.SingleLine = true
	chatEditor.SetText("安静一下，看黑板")

	for {
		e := w.Event()
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(ops, e)
			status, count, rows := st.view()
			logs := st.logs.entries()

			layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(sectionTitle(th, "教师端 · 移动控制")),
				layout.Rigid(bodyText(th, status)),
				layout.Rigid(bodyText(th, fmt.Sprintf("在线 %d 人", count))),
				layout.Rigid(editorRow(th, &chatEditor, "消息内容")),
				layout.Rigid(buttonRow(th,
					buttonSpec{&lockBtn, "锁屏", func() {
						st.broadcast("lockscreen", map[string]any{"on": true, "text": chatEditor.Text()})
					}},
					buttonSpec{&unlockBtn, "解锁", func() {
						st.broadcast("lockscreen", map[string]any{"on": false})
					}},
					buttonSpec{&chatBtn, "发消息", func() {
						st.broadcast("chat", map[string]any{"text": chatEditor.Text(), "from": "教师"})
					}},
					buttonSpec{&demoBtn, "演示", func() {
						st.broadcast("demo", map[string]any{"on": true, "source": "teacher"})
					}},
				)),
				layout.Rigid(sectionTitle(th, "学生名册")),
				layout.Flexed(1, func(gtx C) D {
					return material.List(th, &rosterScroll).Layout(gtx, len(rows), func(gtx C, i int) D {
						return bodyText(th, rows[i])(gtx)
					})
				}),
				layout.Rigid(sectionTitle(th, "事件")),
				layout.Flexed(1, func(gtx C) D {
					return material.List(th, &logScroll).Layout(gtx, len(logs), func(gtx C, i int) D {
						return bodyText(th, logs[i])(gtx)
					})
				}),
			)
			e.Frame(gtx.Ops)
		}
	}
}

func runStudent(w *app.Window, th *material.Theme, ops *op.Ops, defIP, defName, key string) error {
	st := &studentState{status: "未连接"}
	if defName == "" {
		defName = "移动端 " + localIP()
	}

	var (
		ipEditor   widget.Editor
		nameEditor widget.Editor
		keyEditor  widget.Editor
		connect    widget.Clickable
		raise      widget.Clickable
		chat       widget.Clickable
		request    widget.Clickable
		logScroll  widget.List
	)
	ipEditor.SingleLine, nameEditor.SingleLine, keyEditor.SingleLine = true, true, true
	ipEditor.SetText(defIP)
	nameEditor.SetText(defName)
	keyEditor.SetText(key)

	for {
		e := w.Event()
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(ops, e)
			status, locked, lockText, demo := st.view()
			logs := st.logs.entries()

			if locked {
				if lockText == "" {
					lockText = "教师已锁定屏幕"
				}
				layout.Center.Layout(gtx, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(headline(th, "屏幕已锁定")),
						layout.Rigid(bodyText(th, lockText)),
					)
				})
				e.Frame(gtx.Ops)
				continue
			}

			layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(sectionTitle(th, "学生端 · 移动课堂")),
				layout.Rigid(editorRow(th, &ipEditor, "教师 IP")),
				layout.Rigid(editorRow(th, &nameEditor, "本机名称")),
				layout.Rigid(editorRow(th, &keyEditor, "共享密钥（可留空）")),
				layout.Rigid(buttonRow(th,
					buttonSpec{&connect, "连接", func() {
						go st.connect(strings.TrimSpace(ipEditor.Text()), strings.TrimSpace(nameEditor.Text()), strings.TrimSpace(keyEditor.Text()))
					}},
					buttonSpec{&raise, "举手", func() {
						st.send("raise_hand", map[string]any{"on": true})
					}},
					buttonSpec{&chat, "发消息", func() {
						st.send("chat", map[string]any{"text": "老师，我这里有问题"})
					}},
					buttonSpec{&request, "请求广播", func() {
						st.send("broadcast_request", map[string]any{})
					}},
				)),
				layout.Rigid(bodyText(th, status)),
				layout.Rigid(bodyText(th, demoNote(demo))),
				layout.Flexed(1, func(gtx C) D {
					return material.List(th, &logScroll).Layout(gtx, len(logs), func(gtx C, i int) D {
						return bodyText(th, logs[i])(gtx)
					})
				}),
			)
			e.Frame(gtx.Ops)
		}
	}
}

func demoNote(demo bool) string {
	if !demo {
		return ""
	}
	return "教师正在演示，画面由桌面端提供"
}

// ---------------------------------------------------------------- 小组件

type buttonSpec struct {
	click *widget.Clickable
	label string
	onTap func()
}

func buttonRow(th *material.Theme, specs ...buttonSpec) layout.Widget {
	return func(gtx C) D {
		children := make([]layout.FlexChild, 0, len(specs))
		for _, spec := range specs {
			spec := spec
			children = append(children, layout.Flexed(1, func(gtx C) D {
				if spec.click.Clicked(gtx) && spec.onTap != nil {
					spec.onTap()
				}
				return material.Button(th, spec.click, spec.label).Layout(gtx)
			}))
		}
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Spacing: layout.SpaceEvenly}.Layout(gtx, children...)
		})
	}
}

func sectionTitle(th *material.Theme, text string) layout.Widget {
	return func(gtx C) D {
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(2)}.Layout(gtx, material.H6(th, text).Layout)
	}
}

func headline(th *material.Theme, text string) layout.Widget {
	return func(gtx C) D {
		return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(6)}.Layout(gtx, material.H5(th, text).Layout)
	}
}

func bodyText(th *material.Theme, text string) layout.Widget {
	return func(gtx C) D {
		return layout.Inset{Top: unit.Dp(1), Bottom: unit.Dp(1)}.Layout(gtx, material.Body1(th, text).Layout)
	}
}

func editorRow(th *material.Theme, ed *widget.Editor, hint string) layout.Widget {
	return func(gtx C) D {
		return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2)}.Layout(gtx, material.Editor(th, ed, hint).Layout)
	}
}
