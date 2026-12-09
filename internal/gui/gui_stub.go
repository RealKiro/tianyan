//go:build !windows && !cgo

// Package gui provides a no-op fallback for non-Windows builds without cgo
// (e.g. static Linux deb cross-builds where Gio's X11/GL backend is
// unavailable).
//
// In that case the teacher keeps running as a service. There is no web console:
// either rebuild the shell with cgo, ship the Qt shell (desktop/), or pass
// -headless and drive the service from another process.
package gui

import (
	"log"
)

// Options configures the teacher console window.
type Options struct {
	HTTPAddr string
	Title    string
	Version  string
}

// Run reports that the native GUI is unavailable and returns immediately; the
// caller keeps the classroom service running.
func Run(opts Options) error {
	log.Printf("gui: 当前构建没有原生界面（非 Windows 且 CGO=0）。"+
		"请使用 Qt 外壳（desktop/）或重新以 cgo 构建；服务仍在 http://%s 提供 IPC。", opts.HTTPAddr)
	return nil
}
