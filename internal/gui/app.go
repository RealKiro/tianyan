//go:build windows || cgo

package gui

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Options configures the native teacher console window.
type Options struct {
	HTTPAddr string // local teacher service address, e.g. "127.0.0.1:8080"
	Title    string
	Version  string // e.g. "v1.0.0 · Beta 测试版"
}

// UI holds all long-lived widget state; Gio is immediate-mode so state lives
// here and widgets are laid out/bound every frame.
type UI struct {
	client *Client

	toolbar      []*iconBtn
	side         []*sideBtn
	search       widget.Editor
	viewGrid     smallBtn
	viewList     smallBtn
	selectAll    smallBtn
	lockView     smallBtn
	zoomOut      smallBtn
	zoomIn       smallBtn
	sortBtn      smallBtn
	collapseCtrl smallBtn
	studentRows  map[string]*widget.Clickable

	ctrlRows   []*toggleRow
	volSpeaker widget.Float
	lastVolume int

	page      string // active side page: students / files / policy / exam ...
	listMode  bool
	showCtrl  bool
	frameTick int

	version    string
	netAt      time.Time
	netSummary string

	statusMsg string
}

// Run starts the native GUI event loop. It blocks until the window closes.
func Run(opts Options) error {
	if opts.Title == "" {
		opts.Title = "天眼 · 电子教室 教师端"
	}

	ui := &UI{
		page:        "students",
		showCtrl:    true,
		version:     opts.Version,
		studentRows: map[string]*widget.Clickable{},
	}
	ui.initWidgets()

	redraw := make(chan struct{}, 1)
	ui.client = NewClient(opts.HTTPAddr, func() {
		select {
		case redraw <- struct{}{}:
		default:
		}
	})
	done := make(chan struct{})
	defer close(done)
	ui.client.Start(done)

	w := new(app.Window)
	w.Option(app.Title(opts.Title), app.Size(unit.Dp(1366), unit.Dp(768)))

	errCh := make(chan error, 1)
	go func() {
		var ops op.Ops
		for {
			e := w.Event()
			switch e := e.(type) {
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				ui.frame(gtx)
				e.Frame(&ops)
			case app.DestroyEvent:
				errCh <- e.Err
				return
			}
		}
	}()

	// A gentle redraw tick keeps thumbnails and status fresh even if a
	// websocket push is missed (e.g. during reconnect).
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-redraw:
			w.Invalidate()
		case <-ticker.C:
			w.Invalidate()
		case err := <-errCh:
			return err
		}
	}
}

// ---------- widget setup ----------
func (u *UI) initWidgets() {
	u.toolbar = buildToolbar()
	u.side = buildSidebar()
	u.search.SingleLine = true
	u.volSpeaker.Value = 0.6
	u.lastVolume = -1

	u.selectAll.Label = "全选/全不选"
	u.viewGrid.Label = "▦"
	u.viewGrid.Active = true
	u.viewList.Label = "☰"
	u.lockView.Label = "锁定视图"
	u.zoomOut.Label = "－"
	u.zoomIn.Label = "＋"
	u.sortBtn.Label = "排序"
	u.collapseCtrl.Label = "折叠面板"

	u.ctrlRows = []*toggleRow{
		{Label: "黑屏肃静"},
		{Label: "联网权限"},
		{Label: "举手权限"},
		{Label: "发送消息"},
		{Label: "发送文件"},
		{Label: "键鼠控制"},
		{Label: "U盘访问"},
	}
}

// ---------- frame ----------
func (u *UI) frame(gtx layout.Context) {
	students, frames, reqs, demo, msgs, status, up := u.client.Snapshot()

	// Bind interactions before drawing.
	u.bind(gtx, students)

	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.titlebar(gtx, up, status)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.menuBar(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.toolbarArea(gtx, demo)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return u.mainArea(gtx, students, frames, reqs, msgs)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.statusbar(gtx, students, demo)
		}),
	)
}

// ---------- helpers ----------
func (u *UI) bind(gtx layout.Context, students []Student) {
	if _, changed := u.search.Update(gtx); changed {
		u.client.mu.Lock()
		u.client.Query = u.search.Text()
		u.client.mu.Unlock()
	}
	if u.selectAll.Clickable.Clicked(gtx) {
		u.client.mu.Lock()
		all := len(u.client.Selected) == 0
		u.client.Selected = map[string]bool{}
		if all {
			for _, s := range students {
				u.client.Selected[s.ID] = true
			}
		}
		u.client.mu.Unlock()
	}
	if u.viewGrid.Clickable.Clicked(gtx) {
		u.listMode = false
		u.viewGrid.Active = true
		u.viewList.Active = false
	}
	if u.viewList.Clickable.Clicked(gtx) {
		u.listMode = true
		u.viewGrid.Active = false
		u.viewList.Active = true
	}
	if u.zoomOut.Clickable.Clicked(gtx) {
		u.client.mu.Lock()
		if u.client.Zoom > 0.5 {
			u.client.Zoom -= 0.1
		}
		u.client.mu.Unlock()
	}
	if u.zoomIn.Clickable.Clicked(gtx) {
		u.client.mu.Lock()
		if u.client.Zoom < 2.0 {
			u.client.Zoom += 0.1
		}
		u.client.mu.Unlock()
	}
	if u.sortBtn.Clickable.Clicked(gtx) {
		u.client.mu.Lock()
		switch u.client.SortBy {
		case "name":
			u.client.SortBy = "ip"
		case "ip":
			u.client.SortBy = "id"
		default:
			u.client.SortBy = "name"
		}
		u.sortBtn.Label = "排序:" + map[string]string{"name": "名称", "ip": "IP", "id": "编号"}[u.client.SortBy]
		u.client.mu.Unlock()
	}
	if u.collapseCtrl.Clickable.Clicked(gtx) {
		u.showCtrl = !u.showCtrl
		if u.showCtrl {
			u.collapseCtrl.Label = "折叠面板"
		} else {
			u.collapseCtrl.Label = "展开面板"
		}
	}

	for _, b := range u.toolbar {
		if b.Clickable.Clicked(gtx) {
			u.onToolbar(b.Label)
		}
	}
	for _, b := range u.side {
		if b.Clickable.Clicked(gtx) {
			u.page = sidePageForLabel(b.Label)
		}
	}

	for _, s := range students {
		if c, ok := u.studentRows[s.ID]; ok && c.Clicked(gtx) {
			u.client.mu.Lock()
			u.client.Selected[s.ID] = !u.client.Selected[s.ID]
			u.client.mu.Unlock()
		}
	}

	for _, r := range u.ctrlRows {
		if r.Allow.Clicked(gtx) {
			u.onToggle(r.Label, true)
		}
		if r.Deny.Clicked(gtx) {
			u.onToggle(r.Label, false)
		}
	}

	// 音量：拖动后按整数百分比下发，避免每帧刷命令。
	if v := int(u.volSpeaker.Value*100 + 0.5); v != u.lastVolume {
		u.lastVolume = v
		u.client.Command(map[string]any{"volume": map[string]any{"level": v}})
	}
}

func sidePageForLabel(label string) string {
	switch label {
	case "文件分发":
		return "files-dist"
	case "文件提交":
		return "files-recv"
	case "文件共享":
		return "files-share"
	case "策略管理":
		return "policy"
	case "课程报告":
		return "report"
	case "考试":
		return "exam"
	case "共享白板":
		return "board"
	default:
		return "students"
	}
}

// sorted/filtered students.
func (u *UI) visibleStudents(students []Student) []Student {
	u.client.mu.RLock()
	q := strings.ToLower(strings.TrimSpace(u.client.Query))
	grp := u.client.Group
	sortBy := u.client.SortBy
	hideOff := u.client.HideOff
	u.client.mu.RUnlock()

	out := make([]Student, 0, len(students))
	for _, s := range students {
		if hideOff && !s.Online {
			continue
		}
		if grp != "" && s.Group != grp {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(s.Name), q) &&
			!strings.Contains(strings.ToLower(s.IP), q) &&
			!strings.Contains(strings.ToLower(s.StudentID), q) {
			continue
		}
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		switch sortBy {
		case "ip":
			return out[i].IP < out[j].IP
		case "id":
			return out[i].StudentID < out[j].StudentID
		default:
			return out[i].Name < out[j].Name
		}
	})
	return out
}

// onToggle maps a control-center row to a real backend command. Rows whose
// capability does not exist yet report that instead of pretending to work.
func (u *UI) onToggle(label string, allow bool) {
	switch label {
	case "黑屏肃静":
		u.client.Command(map[string]any{"black": map[string]any{"on": allow, "text": "请保持安静"}})
		u.statusMsg = "黑屏肃静：" + onOff(allow)
	case "联网权限":
		u.client.Command(map[string]any{"net": map[string]any{"allow": allow}})
		u.statusMsg = "联网权限：" + allowLabel(allow)
	case "键鼠控制":
		u.client.Command(map[string]any{"lock_input": map[string]any{"on": !allow}})
		u.statusMsg = "键鼠控制：" + allowLabel(allow)
	case "静音":
		u.client.Command(map[string]any{"mute": map[string]any{"on": !allow}})
		u.statusMsg = "静音：" + onOff(!allow)
	case "U盘访问":
		u.client.Command(map[string]any{"blocklist": map[string]any{
			"block_usb_games": !allow, "apps": []string{}, "sites": []string{},
		}})
		u.statusMsg = "U盘访问：" + allowLabel(allow)
	case "举手权限":
		u.statusMsg = "举手权限由学生端本地策略控制，当前版本不支持下发"
	case "发送消息", "发送文件":
		u.statusMsg = label + "：请使用 Qt 原生外壳或教师端菜单"
	}
}

func onOff(on bool) string {
	if on {
		return "开启"
	}
	return "关闭"
}

func allowLabel(on bool) string {
	if on {
		return "允许"
	}
	return "禁止"
}

// onToolbar dispatches a toolbar command to the backend WS protocol.
func (u *UI) onToolbar(label string) {
	switch label {
	case "屏幕广播":
		u.client.Send(map[string]any{"type": "cmd", "ids": []string{}, "cmd": map[string]any{"broadcast": map[string]any{"fullscreen": true, "on": true}}})
	case "语音广播":
		// 麦克风采集由内核的 ffmpeg 管线负责，需教师机安装 ffmpeg。
		u.client.Command(map[string]any{"audio": map[string]any{"on": true}})
		u.statusMsg = "语音广播已开始（需教师机安装 ffmpeg、学生机安装 ffplay）"
	case "学生演示":
		u.client.Command(map[string]any{"demo": map[string]any{"on": true}})
	case "监督控制", "全体遥控":
		u.client.Command(map[string]any{"control": map[string]any{"on": true}})
	case "文件分发":
		log.Println("gui: 文件分发请使用 Web 控制台或后续版本")
	case "锁屏":
		u.client.Command(map[string]any{"lockscreen": map[string]any{"on": true, "text": "请保持安静"}})
	case "黑屏":
		u.client.Command(map[string]any{"black": map[string]any{"on": true}})
	case "静音":
		u.client.Command(map[string]any{"mute": map[string]any{"on": true}})
	case "关机":
		u.client.Command(map[string]any{"power": map[string]any{"action": "shutdown", "delay": 0}})
	case "重启":
		u.client.Command(map[string]any{"power": map[string]any{"action": "reboot", "delay": 0}})
	case "网络影院":
		u.statusMsg = "网络影院需在 Qt 原生外壳中打开（输入视频地址）"
	case "共享白板":
		u.statusMsg = "共享白板需在 Qt 原生外壳中使用（支持笔迹同步）"
	case "远程命令":
		u.client.Command(map[string]any{"remote_cmd": map[string]any{"target": "notepad"}})
		u.statusMsg = "已在选中学生机打开记事本"
	case "远程设置":
		u.client.Command(map[string]any{"remote_settings": map[string]any{
			"allow_net": true, "lock_input": false,
		}})
		u.statusMsg = "已下发远程设置：恢复联网并解除输入锁"
	case "考试", "讨论", "班级管理", "互动", "文件提交", "文件收集", "文件共享":
		u.statusMsg = "【" + label + "】请在 Qt 原生外壳中使用"
	}
}

// ---------- tiny helpers used across layout files ----------
func countOnline(students []Student) int {
	n := 0
	for _, s := range students {
		if s.Online {
			n++
		}
	}
	return n
}

func statusCount(students []Student) string {
	on := 0
	for _, s := range students {
		if s.Online {
			on++
		}
	}
	return fmt.Sprintf("%02d/%02d", on, len(students))
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
