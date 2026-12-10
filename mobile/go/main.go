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

	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type C = layout.Context
type D = layout.Dimensions

const (
	frameJSON  byte = 0x01
	frameImage byte = 0x02
	frameAudio byte = 0x05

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

// readFrame reads one length-prefixed frame of any type.
func readFrame(r io.Reader) (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	if n > maxFrame {
		return 0, nil, errors.New("frame too large")
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	return hdr[0], payload, nil
}

// readMessage reads JSON control frames. Binary frames (screen broadcast
// images, audio PCM) are consumed and skipped rather than treated as a fatal
// protocol error: mobile has no in-process decoder/player, but it must not
// drop the whole connection when the teacher starts a broadcast or voice
// session. The on-screen notice is updated through the corresponding JSON
// control message (demo / audio_state).
func readMessage(r io.Reader) (Message, error) {
	for {
		typ, payload, err := readFrame(r)
		if err != nil {
			return Message{}, err
		}
		if typ != frameJSON {
			continue // skip image/audio binary frames
		}
		var m Message
		if err := json.Unmarshal(payload, &m); err != nil {
			return Message{}, err
		}
		return m, nil
	}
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

// boardPoint is one normalized point of a whiteboard stroke.
type boardPoint struct{ X, Y float64 }

// boardStroke is one stroke rendered on the mobile whiteboard canvas.
type boardStroke struct {
	Color  string
	Width  int
	Points []boardPoint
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

	groupNo      int
	studentID    string // id advertised in hello, used to match group_assign
	lastGroupMsg string
	groupMsgs    []string // recent discussion lines for the list

	audioOn bool // teacher's voice broadcast active (no mobile PCM player)

	boardSeq     int
	boardStrokes []boardStroke // current whiteboard content
}

func (s *studentState) setStatus(text string) {
	s.mu.Lock()
	s.status = text
	s.mu.Unlock()
}

// studentView 是 UI 需要的状态快照。
type studentView struct {
	status    string
	locked    bool
	text      string
	demo      bool
	groupNo   int
	audioOn   bool
	board     []boardStroke // copy of strokes for rendering
	groupMsgs []string
}

func (s *studentState) view() studentView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return studentView{
		status:    s.status,
		locked:    s.locked,
		text:      s.text,
		demo:      s.demo,
		groupNo:   s.groupNo,
		audioOn:   s.audioOn,
		board:     append([]boardStroke(nil), s.boardStrokes...),
		groupMsgs: append([]string(nil), s.groupMsgs...),
	}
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
	s.audioOn = false
	s.groupNo = 0
	s.groupMsgs = nil
	s.boardStrokes = nil
	s.boardSeq = 0
	s.mu.Unlock()
	s.setStatus("已连接 " + addr)
	s.logs.add("已连接 %s", addr)

	// student_id lets the teacher target group assignment / commands at this
	// device; use the device IP so it is stable across reconnects.
	studentID := localIP()
	s.mu.Lock()
	s.studentID = studentID
	s.mu.Unlock()
	if err := writeMessage(conn, newMessage("hello", map[string]any{
		"name":       name,
		"hostname":   name,
		"os":         runtime.GOOS,
		"version":    "mobile",
		"student_id": studentID,
		"width":      0,
		"height":     0,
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
			s.audioOn = false
			s.boardStrokes = nil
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

	case "audio_state":
		var v struct {
			On bool `json:"on"`
		}
		_ = json.Unmarshal(m.Data, &v)
		s.mu.Lock()
		s.audioOn = v.On
		s.mu.Unlock()
		if v.On {
			s.logs.add("语音广播已开始（移动端暂不支持播放，可在桌面端收听）")
		} else {
			s.logs.add("语音广播已结束")
		}

	case "board_stroke":
		var bs struct {
			Seq    int          `json:"seq"`
			Clear  bool         `json:"clear"`
			Color  string       `json:"color"`
			Width  int          `json:"width"`
			Points [][2]float64 `json:"points"`
		}
		if json.Unmarshal(m.Data, &bs) != nil {
			break
		}
		s.mu.Lock()
		if bs.Clear {
			s.boardStrokes = nil
			s.boardSeq = 0
		} else {
			pts := make([]boardPoint, 0, len(bs.Points))
			for _, p := range bs.Points {
				pts = append(pts, boardPoint{X: p[0], Y: p[1]})
			}
			s.boardStrokes = append(s.boardStrokes, boardStroke{Color: bs.Color, Width: bs.Width, Points: pts})
			if len(s.boardStrokes) > 2048 {
				s.boardStrokes = s.boardStrokes[len(s.boardStrokes)-2048:]
			}
			s.boardSeq = bs.Seq
		}
		s.mu.Unlock()

	case "group_assign":
		var ga struct {
			Groups []struct {
				ID    string `json:"id"`
				Group int    `json:"group"`
			} `json:"groups"`
		}
		if json.Unmarshal(m.Data, &ga) != nil {
			break
		}
		// The teacher may send either just this student's mapping or the
		// whole roster. Match on the id advertised in hello.
		s.mu.Lock()
		myID := s.studentID
		s.mu.Unlock()
		for _, gm := range ga.Groups {
			if gm.ID != "" && gm.ID != myID {
				continue
			}
			s.mu.Lock()
			s.groupNo = gm.Group
			s.mu.Unlock()
			s.logs.add("已分到第 %d 组", gm.Group)
			break
		}

	case "group_msg":
		var gm struct {
			Group int    `json:"group"`
			Name  string `json:"name"`
			Text  string `json:"text"`
		}
		if json.Unmarshal(m.Data, &gm) != nil {
			break
		}
		name := gm.Name
		if name == "" {
			name = "组员"
		}
		line := fmt.Sprintf("[%d组] %s：%s", gm.Group, name, gm.Text)
		s.mu.Lock()
		if len(s.groupMsgs) >= maxLogLines {
			s.groupMsgs = s.groupMsgs[len(s.groupMsgs)-maxLogLines+1:]
		}
		s.groupMsgs = append(s.groupMsgs, line)
		s.mu.Unlock()
		s.logs.add("%s", line)
	}
}

// GroupNumber returns the assigned discussion group (0 = none).
func (s *studentState) GroupNumber() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.groupNo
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
	mu        sync.Mutex
	conn      net.Conn
	name      string
	ip        string
	osName    string
	version   string
	studentID string
	raised    bool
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
				Name      string `json:"name"`
				OS        string `json:"os"`
				Version   string `json:"version"`
				StudentID string `json:"student_id"`
			}
			_ = json.Unmarshal(m.Data, &h)
			p.mu.Lock()
			if h.Name != "" {
				p.name = h.Name
			}
			p.osName = h.OS
			p.version = h.Version
			if h.StudentID != "" {
				p.studentID = h.StudentID
			}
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

// assignGroups splits the online students into groupCount groups in round-robin
// order and sends each its own group number. This is the same wire payload the
// desktop kernel uses, so mobile and desktop students share one protocol.
func (t *teacherState) assignGroups(groupCount int) {
	if groupCount < 2 || groupCount > 16 {
		return
	}
	t.mu.Lock()
	peers := make([]*peer, 0, len(t.peers))
	for p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()

	for i, p := range peers {
		p.mu.Lock()
		id := p.studentID
		if id == "" {
			id = p.ip
		}
		p.mu.Unlock()
		_ = writeMessage(p.conn, newMessage("group_assign", map[string]any{
			"groups": []map[string]any{{"id": id, "group": i%groupCount + 1}},
		}))
	}
	t.logs.add("已将 %d 人分为 %d 组", len(peers), groupCount)
}

// relayGroupMessage relays a teacher's line into a specific group and to the
// teacher's own log. Mobile students route group chat through this teacher.
func (t *teacherState) relayGroupMessage(group int, text string) {
	if group <= 0 {
		return
	}
	t.mu.Lock()
	peers := make([]*peer, 0, len(t.peers))
	for p := range t.peers {
		peers = append(peers, p)
	}
	t.mu.Unlock()
	msg := newMessage("group_msg", map[string]any{"group": group, "from": "教师", "name": "教师", "text": text})
	for _, p := range peers {
		_ = writeMessage(p.conn, msg)
	}
	t.logs.add("[%d组] 教师：%s", group, text)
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
		groupBtn     widget.Clickable
		groupSendBtn widget.Clickable
		chatEditor   widget.Editor
		groupEditor  widget.Editor
		groupNumEdit widget.Editor
		rosterScroll widget.List
		logScroll    widget.List
	)
	chatEditor.SingleLine = true
	chatEditor.SetText("安静一下，看黑板")
	groupEditor.SingleLine = true
	groupEditor.SetText("请各组开始讨论")
	groupNumEdit.SingleLine = true
	groupNumEdit.SetText("4")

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
				layout.Rigid(sectionTitle(th, "分组讨论")),
				layout.Rigid(buttonRow(th,
					buttonSpec{&groupBtn, "分组", func() {
						n, _ := strconv.Atoi(strings.TrimSpace(groupNumEdit.Text()))
						st.assignGroups(n)
					}},
				)),
				layout.Rigid(editorRow(th, &groupNumEdit, "组数（2-16）")),
				layout.Rigid(editorRow(th, &groupEditor, "组内发言（发给第1组）")),
				layout.Rigid(buttonRow(th,
					buttonSpec{&groupSendBtn, "发到1组", func() {
						st.relayGroupMessage(1, groupEditor.Text())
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
		ipEditor    widget.Editor
		nameEditor  widget.Editor
		keyEditor   widget.Editor
		groupEditor widget.Editor
		connect     widget.Clickable
		raise       widget.Clickable
		chat        widget.Clickable
		request     widget.Clickable
		groupSend   widget.Clickable
		logScroll   widget.List
	)
	ipEditor.SingleLine, nameEditor.SingleLine, keyEditor.SingleLine = true, true, true
	groupEditor.SingleLine = true
	groupEditor.SetText("我在这里")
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
			sv := st.view()
			logs := st.logs.entries()

			if sv.locked {
				lockText := sv.text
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

			children := []layout.FlexChild{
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
				layout.Rigid(bodyText(th, sv.status)),
				layout.Rigid(bodyText(th, demoNote(sv.demo, sv.audioOn, sv.groupNo))),
			}
			// Group discussion: show group number, an input and a send button.
			if sv.groupNo > 0 {
				children = append(children,
					layout.Rigid(sectionTitle(th, fmt.Sprintf("第 %d 组讨论", sv.groupNo))),
					layout.Rigid(editorRow(th, &groupEditor, "组内发言")),
					layout.Rigid(buttonRow(th, buttonSpec{&groupSend, "发送到本组", func() {
						st.send("group_msg", map[string]any{"group": st.GroupNumber(), "text": groupEditor.Text()})
					}})),
				)
				for _, line := range sv.groupMsgs {
					line := line
					children = append(children, layout.Rigid(bodyText(th, line)))
				}
			}
			// Shared whiteboard: render strokes with Gio canvas.
			if len(sv.board) > 0 {
				children = append(children,
					layout.Rigid(sectionTitle(th, "共享白板")),
					layout.Rigid(boardWidget(th, sv.board)),
				)
			}
			children = append(children, layout.Flexed(1, func(gtx C) D {
				return material.List(th, &logScroll).Layout(gtx, len(logs), func(gtx C, i int) D {
					return bodyText(th, logs[i])(gtx)
				})
			}))
			layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			e.Frame(gtx.Ops)
		}
	}
}

func demoNote(demo, audioOn bool, group int) string {
	var notes []string
	if demo {
		notes = append(notes, "教师正在演示，画面由桌面端提供")
	}
	if audioOn {
		notes = append(notes, "语音广播中（移动端暂不支持播放）")
	}
	return strings.Join(notes, " · ")
}

// parseHexColor parses "#rrggbb" or a few CSS color names, defaulting to ink.
func parseHexColor(s string) color.NRGBA {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "red":
		return color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	case "blue":
		return color.NRGBA{R: 33, G: 100, B: 210, A: 255}
	case "green":
		return color.NRGBA{R: 30, G: 150, B: 70, A: 255}
	case "black", "":
		return color.NRGBA{R: 32, G: 38, B: 48, A: 255}
	}
	v := strings.TrimPrefix(s, "#")
	if len(v) != 6 {
		return color.NRGBA{R: 32, G: 38, B: 48, A: 255}
	}
	r, e1 := strconv.ParseUint(v[0:2], 16, 8)
	g, e2 := strconv.ParseUint(v[2:4], 16, 8)
	b, e3 := strconv.ParseUint(v[4:6], 16, 8)
	if e1 != nil || e2 != nil || e3 != nil {
		return color.NRGBA{R: 32, G: 38, B: 48, A: 255}
	}
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

// boardWidget renders normalized board strokes onto a fixed-height canvas.
// Stroke points are in 0..1 coordinates, matching the desktop protocol.
func boardWidget(th *material.Theme, strokes []boardStroke) layout.Widget {
	return func(gtx C) D {
		h := gtx.Dp(unit.Dp(220))
		w := gtx.Constraints.Max.X
		if w <= 0 {
			w = gtx.Dp(unit.Dp(300))
		}
		defer clip.Rect(image.Rect(0, 0, w, h)).Push(gtx.Ops).Pop()
		paint.Fill(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		for _, s := range strokes {
			if len(s.Points) == 0 {
				continue
			}
			col := parseHexColor(s.Color)
			width := s.Width
			if width <= 0 {
				width = 3
			}
			drawGioStroke(gtx, s.Points, w, h, gtx.Dp(unit.Dp(float32(width))), col)
		}
		return layout.Dimensions{Size: image.Point{X: w, Y: h}}
	}
}

// drawGioStroke draws a polyline by connecting consecutive points with thick
// segments plus round joins, using only Gio 0.10 primitives (Path + RRect).
func drawGioStroke(gtx C, pts []boardPoint, w, h, thick int, col color.NRGBA) {
	toPx := func(p boardPoint) f32.Point {
		return f32.Pt(float32(p.X*float64(w)), float32(p.Y*float64(h)))
	}
	r := float32(thick) / 2
	for i, p := range pts {
		px := toPx(p)
		// Round join/cap: an RRect with width==height and radius==half.
		cap := clip.RRect{
			Rect: image.Rect(int(px.X-r), int(px.Y-r), int(px.X+r), int(px.Y+r)),
			SE:   int(r), SW: int(r), NW: int(r), NE: int(r),
		}
		paint.FillShape(gtx.Ops, col, cap.Op(gtx.Ops))
		if i == 0 {
			continue
		}
		prev := toPx(pts[i-1])
		dx, dy := px.X-prev.X, px.Y-prev.Y
		length := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		if length == 0 {
			continue
		}
		nx, ny := -dy/length*r, dx/length*r
		var path clip.Path
		path.Begin(gtx.Ops)
		path.MoveTo(f32.Pt(prev.X+nx, prev.Y+ny))
		path.LineTo(f32.Pt(px.X+nx, px.Y+ny))
		path.LineTo(f32.Pt(px.X-nx, px.Y-ny))
		path.LineTo(f32.Pt(prev.X-nx, prev.Y-ny))
		path.Close()
		paint.FillShape(gtx.Ops, col, clip.Outline{Path: path.End()}.Op())
	}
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
