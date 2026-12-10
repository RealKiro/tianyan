//go:build cgo || windows

package main

// hasGUIBackend 报告当前构建是否带有可用的 gio 图形后端。
//
// 判定必须放在编译期，因为运行时无法区分「同一架构的 cgo / 非 cgo 构建」：
//   - Windows：gio 走 D3D11，纯 Go 实现，CGO_ENABLED=0 也能开窗（dist.sh 刻意
//     用 0 打出无依赖的便携二进制）
//   - macOS：Metal 后端是 .m 文件，没有 cgo 根本编不过，走到这里必然是 cgo
//   - Linux：X11 / Wayland / EGL 全部依赖 cgo，CGO_ENABLED=0 时这些文件被 Go
//     整体排除（import "C" 的文件在 !cgo 下不参与编译），窗口必然起不来。
//     信创平台（loong64 / mips64le / kylin arm64）正是这种交叉编译场景。
func hasGUIBackend() bool { return true }
