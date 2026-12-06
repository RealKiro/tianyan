package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"sync"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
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
		c.status = "Connection failed: " + err.Error()
		return
	}
	c.mu.Lock()
	c.conn = conn
	c.status = "Connected to " + host + ":5555"
	c.mu.Unlock()
	_ = c.send("hello", map[string]any{"name": name, "hostname": name, "os": "mobile-go", "width": 0, "height": 0, "version": "mobile-go"})
}

func main() {
	role := flag.String("role", defaultRole, "student or teacher")
	flag.Parse()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("TianYan " + *role))
		if err := run(w, *role); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, role string) error {
	th := material.NewTheme()
	c := &client{role: role, status: "Offline"}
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
		e := w.Event()
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(material.H4(th, "TianYan "+role).Layout),
				layout.Rigid(func(gtx C) D { return material.Editor(th, ip, "Teacher IP").Layout(gtx) }),
				layout.Rigid(func(gtx C) D { return material.Editor(th, name, "Name").Layout(gtx) }),
				layout.Rigid(func(gtx C) D { return material.Button(th, connect, "Connect").Layout(gtx) }),
				layout.Rigid(material.Body1(th, c.status).Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Spacing: layout.SpaceEvenly}.Layout(gtx,
						layout.Flexed(1, material.Button(th, raise, "Raise hand").Layout),
						layout.Flexed(1, material.Button(th, message, "Message").Layout),
						layout.Flexed(1, material.Button(th, broadcast, "Broadcast request").Layout))
				}),
			)
			if connect.Clicked(gtx) {
				go c.connect(ip.Text(), name.Text())
			}
			if raise.Clicked(gtx) {
				go c.send("raise", map[string]any{"on": true})
			}
			if message.Clicked(gtx) {
				go c.send("chat", map[string]any{"text": "Tablet message"})
			}
			if broadcast.Clicked(gtx) {
				go c.send("broadcast_req", map[string]any{})
			}
			e.Frame(gtx.Ops)
		}
	}
}
