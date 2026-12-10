//go:build !cgo && !windows

package main

// hasGUIBackend 报告当前构建是否带有可用的 gio 图形后端。
//
// 非 cgo 的 Linux 构建（信创平台交叉编译：loong64 / mips64le / kylin arm64）
// 里，gio 的 X11 / Wayland / EGL 后端因依赖 cgo 被整体排除，NewWindow 只会
// 立刻失败。这里返回 false，让 main 直接走服务模式，而不是启动后闪退。
func hasGUIBackend() bool { return false }
