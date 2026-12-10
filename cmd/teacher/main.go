// Command teacher runs the 天眼 (TianYan) classroom service and its native
// desktop shell.
//
// Architecture (see docs/HYBRID.md): this binary owns the classroom core —
// discovery, roster, protocol, command dispatch, file transfer and the local
// HTTP/WebSocket API. The user interface is a separate native process:
//
//  1. tianyan-shell (Qt 6) next to the binary — preferred, full native UI with
//     hardware-friendly capture and audio in future releases;
//  2. otherwise the built-in Gio window (pure Go, still native, no browser).
//
// Run with -headless to expose only the service; the shell then drives the UI.
// Browsers are not supported: the HTTP listener is an internal IPC channel and
// deliberately serves no web console.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"tianyan/internal/gui"
	"tianyan/internal/teacher"
	"tianyan/internal/version"
)

func main() {
	cfg := teacher.DefaultConfig()
	headless := flag.Bool("headless", false, "只运行课堂服务，界面交给外部原生外壳")
	shellPath := flag.String("shell", "", "指定原生外壳可执行文件（默认在程序目录查找 tianyan-shell）")
	flag.StringVar(&cfg.Name, "name", cfg.Name, "教师机名称")
	flag.IntVar(&cfg.ControlPort, "port", cfg.ControlPort, "学生控制 TCP 端口")
	flag.StringVar(&cfg.HTTPAddr, "http", cfg.HTTPAddr, "本地服务监听地址（内部 IPC，非网页控制台）")
	flag.StringVar(&cfg.DataDir, "data", cfg.DataDir, "数据/接收作业目录")
	flag.StringVar(&cfg.AuthKey, "key", "", "共享认证密钥（留空则不认证）")
	flag.IntVar(&cfg.DemoFPS, "demo-fps", cfg.DemoFPS, "屏幕广播帧率（教师屏幕广播；百兆局域网建议 5）")
	flag.IntVar(&cfg.DemoWidth, "demo-width", cfg.DemoWidth, "屏幕广播帧最大宽度，0=原始分辨率（百兆局域网建议 1280）")
	flag.IntVar(&cfg.DemoQuality, "demo-quality", cfg.DemoQuality, "屏幕广播 JPEG 质量 1..100")
	flag.Parse()

	// -H=windowsgui builds have no console, so a silent log.Fatal looked
	// exactly like a crash on double-click. Always persist a log file.
	if err := initLogFile(); err != nil {
		log.Printf("teacher: log file: %v", err)
	}
	log.Printf("=== %s ===", version.Name())

	s, err := teacher.New(cfg)
	if err != nil {
		exitError(fmt.Errorf("初始化失败: %w", err))
	}

	// The service owns the ports; the UI process talks to it over loopback.
	srvErr := make(chan error, 1)
	go func() { srvErr <- s.Run() }()
	local := loopbackAddr(cfg.HTTPAddr)
	log.Printf("天眼课堂服务已启动（本地 IPC http://%s · 学生控制 :%d）", local, cfg.ControlPort)

	if *headless {
		// The parent shell waits for this line before showing its window.
		fmt.Printf("TIANYAN_READY http://%s\n", local)
		exitError(<-srvErr)
		return
	}

	// Preferred: the Qt shell, which renders the 极域-style console natively.
	if path := findShell(*shellPath); path != "" {
		log.Printf("启动原生外壳: %s", path)
		if err := runShell(path, local); err != nil {
			log.Printf("teacher: 外壳退出: %v（回退内置窗口）", err)
		} else {
			log.Printf("外壳已关闭，教师端退出")
			return
		}
	}

	// 信创平台（loong64 / mips64le / kylin arm64）是 CGO_ENABLED=0 交叉编译的，
	// gio 的 X11/Wayland 后端依赖 cgo 会被整体排除，窗口必然起不来。这种构建
	// 直接按服务模式运行：学生端照常连接，界面交给 tianyan-shell。
	if !hasGUIBackend() {
		log.Printf("teacher: 本构建无图形后端（%s/%s, 非 cgo），以服务模式运行", runtime.GOOS, runtime.GOARCH)
		fmt.Fprintf(os.Stderr, "教师端在此架构上以服务模式运行，学生控制端口 :%d 可正常使用。\n", cfg.ControlPort)
		fmt.Fprintln(os.Stderr, "需要图形界面时：在目标机器上以 CGO_ENABLED=1 自行编译，")
		fmt.Fprintln(os.Stderr, "或放入 tianyan-shell（Qt 6 外壳）后重新启动。")
		fmt.Printf("TIANYAN_READY http://%s\n", local)
		exitError(<-srvErr)
		return
	}

	// Built-in Gio window: pure Go, still a real native window.
	log.Printf("使用内置原生窗口")
	if err := gui.Run(gui.Options{HTTPAddr: local, Version: version.Display()}); err != nil {
		// 不直接退出：课堂服务已经在跑，学生端仍能连接和接收指令。
		// 常见原因是缺少 X11/OpenGL 或显卡驱动（无头服务器、远程精简系统）。
		log.Printf("teacher: 内置窗口启动失败: %v", err)
		fmt.Fprintln(os.Stderr, "内置窗口无法启动（缺少 X11/OpenGL 或显卡驱动）。")
		fmt.Fprintln(os.Stderr, "课堂服务仍在运行；按 Ctrl+C 退出，或改用 -headless 配合 tianyan-shell。")
		exitError(<-srvErr)
		return
	}
	exitError(<-srvErr)
}

// loopbackAddr turns ":8080" into "127.0.0.1:8080" for local UI clients.
func loopbackAddr(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return "127.0.0.1" + addr
	}
	return addr
}

// findShell locates the native shell binary: an explicit -shell wins, then the
// executable's own directory (portable layout), then a local dev build.
func findShell(explicit string) string {
	name := "tianyan-shell"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	candidates := make([]string, 0, 4)
	if explicit != "" {
		candidates = append(candidates, explicit)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, name),
			filepath.Join(dir, "shell", name),
			filepath.Join(dir, "..", "shell", name),
		)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(c)
			if err != nil {
				return c
			}
			return abs
		}
	}
	return ""
}

// runShell starts the UI process and waits for it to exit.
func runShell(path, local string) error {
	cmd := exec.Command(path, "-url", "http://"+local)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Wait()
}

// initLogFile redirects logs to <exe dir>/teacher.log so failures are
// inspectable even in a windowsgui (no-console) build.
func initLogFile() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "teacher.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags)
	return nil
}

// exitError logs an error with a visible delay (so the log is flushed) then
// exits. In GUI builds there is no console; the log file is the diagnostics.
func exitError(err error) {
	if err == nil {
		return
	}
	log.Printf("teacher: 致命错误: %v", err)
	time.Sleep(200 * time.Millisecond)
	os.Exit(1)
}
