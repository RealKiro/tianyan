package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"image/color"
	"io"
	"net"
	"os"
	"sync"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type C = layout.Context
type D = layout.Dimensions

type client struct {
	mu     sync.Mutex
	conn   net.Conn
	role   string
	status string
}

var defaultRole = "student"

func (c *client) send(kind string, data any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	b, _ := json.Marshal(map[string]any{"type": kind, "data": data})
	h := []byte{1, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(h[1:], uint32(len(b)))
	if _, err := c.conn.Write(h); err != nil {
		return err
	}
	_, err := c.conn.Write(b)
	return err
}

func (c *client) connect(host, name string) {
	conn, err := net.Dial("tcp", host+":5555")
	if err != nil {
		c.status = "连接失败: " + err.Error()
		return
	}
	c.mu.Lock()
	c.conn = conn
	c.status = "已连接 " + host + ":5555"
	c.mu.Unlock()
	_ = c.send("hello", map[string]any{"name": name, "hostname": name, "os": "mobile-go", "width": 0, "height": 0, "version": "mobile-go"})
}

func main() {
	role := flag.String("role", defaultRole, "student or teacher")
	flag.Parse()
	go func() {
		w := app.NewWindow(app.Title("TianYan " + *role))
		if err := run(w, *role); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, role string) error {
	th := material.NewTheme(gofont.Collection())
	c := &client{role: role, status: "未连接"}
	var ops op.Ops
	ip, name := new(widget.Editor), new(widget.Editor)
	ip.SingleLine, name.SingleLine = true, true
	ip.SetText("192.168.1.10")
	name.SetText("Tablet " + role)
	connect := new(widget.Clickable)
	raise := new(widget.Clickable)
	message := new(widget.Clickable)
	broadcast := new(widget.Clickable)
	for {
		e := <-w.Events()
		switch e := e.(type) {
		case system.DestroyEvent:
			return e.Err
		case system.FrameEvent:
			gtx := layout.NewContext(&ops, e)
			layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(material.H4(th, "TianYan "+role).Layout),
				layout.Rigid(func(gtx C) D { return material.Editor(th, ip, "教师 IP").Layout(gtx) }),
				layout.Rigid(func(gtx C) D { return material.Editor(th, name, "名称").Layout(gtx) }),
				layout.Rigid(func(gtx C) D { return material.Button(th, connect, "连接").Layout(gtx) }),
				layout.Rigid(material.Body1(th, c.status).Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Spacing: layout.SpaceEvenly}.Layout(gtx,
						layout.Flexed(1, material.Button(th, raise, "举手").Layout),
						layout.Flexed(1, material.Button(th, message, "消息").Layout),
						layout.Flexed(1, material.Button(th, broadcast, "广播请求").Layout))
				}),
			)
			if connect.Clicked(gtx) {
				go c.connect(ip.Text(), name.Text())
			}
			if raise.Clicked(gtx) {
				go c.send("raise", map[string]any{"on": true})
			}
			if message.Clicked(gtx) {
				go c.send("chat", map[string]any{"text": "移动端消息"})
			}
			if broadcast.Clicked(gtx) {
				go c.send("broadcast_req", map[string]any{})
			}
			e.Frame(gtx.Ops)
		}
	}
}

var _ = io.EOF
var _ = color.White
var _ = unit.Dp
