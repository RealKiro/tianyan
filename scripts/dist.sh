#!/usr/bin/env bash
# dist.sh builds the teacher/student binaries for one platform target and
# assembles a distributable directory (dist/<name>/) with docs and
# platform-specific helpers (systemd units, autostart desktop entry,
# macOS .app bundle). CI compresses the directory per-platform.
#
# Usage: scripts/dist.sh <name> <goos> [debarch]
# Env:   VERSION (release tag), CGO_ENABLED, GOARCH via go env or env
set -euo pipefail

NAME="${1:?usage: dist.sh <name> <goos> [debarch]}"
GOOS="${2:?usage: dist.sh <name> <goos> [debarch]}"
DEBARCH="${3:-}"

VERSION="${VERSION:-dev}"
# 发布通道：alpha（预览）/ beta（测试，默认）/ stable（正式）
CHANNEL="${CHANNEL:-beta}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

LDFLAGS="-s -w \
  -X tianyan/internal/student.Version=${VERSION} \
  -X tianyan/internal/version.Version=${VERSION} \
  -X tianyan/internal/version.Channel=${CHANNEL}"
OUT="dist/$NAME"
mkdir -p "$OUT/bin" "$OUT/docs"

EXE=""
if [ "$GOOS" = "windows" ]; then EXE=".exe"; fi

# Windows icon resources (.syso) are committed under assets/icons so CI does
# not need rcedit/windres. Go auto-links .syso files placed in the package dir.
inject_icons() {
  if [ "$GOOS" != "windows" ] || [ "${GOARCH:-amd64}" != "amd64" ]; then return; fi
  if [ -f assets/icons/resource-teacher.syso ]; then
    cp assets/icons/resource-teacher.syso cmd/teacher/resource.syso
  fi
  if [ -f assets/icons/resource-student.syso ]; then
    cp assets/icons/resource-student.syso cmd/student/resource.syso
  fi
}
cleanup_icons() {
  rm -f cmd/teacher/resource.syso cmd/student/resource.syso
}
trap cleanup_icons EXIT
inject_icons

build() { # build <pkg> <output>
  # darwin/amd64 on an arm64 runner: point clang at the x86_64 slice.
  if [ "$GOOS" = "darwin" ] && [ "${GOARCH:-}" = "amd64" ] && [ "$(uname -m)" = "arm64" ]; then
    export CC="$(xcrun -f clang) -arch x86_64"
  fi
  if [ "$GOOS" = "windows" ]; then
    # Gio native GUI is pure Go on Windows; force CGO off for a dependency-free
    # portable binary (also smaller and reproducible).
    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="${GOARCH:-}" \
      go build -trimpath -ldflags "$LDFLAGS -H=windowsgui" -o "$1" "$2"
  # 只有目标架构等于宿主架构时才启用 cgo：交叉编译目标没有对应的 C 交叉
  # 工具链，CGO_ENABLED=1 会让 x86 gcc 去汇编 arm64/loong64/mips64 的
  # runtime/cgo 汇编文件并直接报错。注意必须用 GOHOSTARCH，不能用
  # `go env GOARCH` —— 后者会被环境变量 GOARCH 覆盖，导致判断恒为真。
  elif [ "$2" = "./cmd/teacher" ] && [ "${GUI_CGO:-1}" = "1" ] && [ "${GOARCH:-$(go env GOHOSTARCH)}" = "$(go env GOHOSTARCH)" ]; then
    # Teacher native GUI (Gio) needs cgo + X11/GL on Linux, Cocoa on macOS.
    # Student stays static (CGO=0) for dependency-free deb packages.
    CGO_ENABLED=1 GOOS="$GOOS" GOARCH="${GOARCH:-}" \
      go build -trimpath -ldflags "$LDFLAGS" -o "$1" "$2"
  else
    CGO_ENABLED="${CGO_ENABLED:-0}" GOOS="$GOOS" GOARCH="${GOARCH:-}" \
      go build -trimpath -ldflags "$LDFLAGS" -o "$1" "$2"
  fi
}

# The teacher binary is only meaningful on desktop platforms.
case "$GOOS" in
windows | darwin | linux)
  build "$OUT/bin/teacher$EXE" ./cmd/teacher
  ;;
esac
build "$OUT/bin/student$EXE" ./cmd/student

# Native shell (Qt 6) is built by .github/workflows/desktop.yml. When it has
# been built locally, bundle it next to the kernel so teacher.exe finds it.
for cand in "desktop/build/Release/tianyan-shell$EXE" "desktop/build/tianyan-shell$EXE"; do
  if [ -f "$cand" ]; then
    cp "$cand" "$OUT/bin/"
    echo "bundled native shell: $cand"
    break
  fi
done

cp README.md LICENSE "$OUT/docs/"
if [ -d docs ] && ls docs/*.svg >/dev/null 2>&1; then cp docs/*.svg "$OUT/docs/"; fi

# Linux: systemd units + a graphical autostart entry for the student.
if [ "$GOOS" = "linux" ]; then
  mkdir -p "$OUT/systemd"
  cat > "$OUT/systemd/tianyan-student.service" <<'EOF'
[Unit]
Description=TianYan student client
After=graphical-session.target

[Service]
Type=simple
ExecStart=/opt/tianyan/bin/student
Restart=always
RestartSec=3

[Install]
WantedBy=graphical-session.target
EOF
  cat > "$OUT/systemd/tianyan-teacher.service" <<'EOF'
[Unit]
Description=TianYan teacher server
After=network.target

[Service]
Type=simple
ExecStart=/opt/tianyan/bin/teacher
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
  mkdir -p "$OUT/autostart"
  cat > "$OUT/autostart/tianyan-student.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=TianYan Student
Exec=/opt/tianyan/bin/student
Hidden=false
X-GNOME-Autostart-enabled=true
EOF
fi

# macOS: wrap the binaries in .app bundles (unsigned; right-click → open
# on first launch, or `xattr -cr` after download).
if [ "$GOOS" = "darwin" ]; then
  for app in student teacher; do
    name="TianYan-Student"
    bin="student"
    if [ "$app" = "teacher" ]; then name="TianYan-Teacher"; bin="teacher"; fi
    mkdir -p "$OUT/$name.app/Contents/MacOS"
    cp "$OUT/bin/$bin" "$OUT/$name.app/Contents/MacOS/$bin"
    cat > "$OUT/$name.app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>$name</string>
  <key>CFBundleExecutable</key><string>$bin</string>
  <key>CFBundleIdentifier</key><string>io.tianyan.$app</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>10.13</string>
</dict></plist>
EOF
    codesign --force -s - "$OUT/$name.app" 2>/dev/null || true
    rm "$OUT/$name.app/Contents/MacOS/$bin.tmp" 2>/dev/null || true
  done
fi

# Windows: assemble a portable (zip-ready) directory with one-click launchers.
if [ "$GOOS" = "windows" ]; then
  cp assets/icons/tianyan.ico "$OUT/" 2>/dev/null || true
  cat > "$OUT/启动教师端.bat" <<'EOF'
@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo 正在启动天眼电子教室教师端（原生窗口）...
start "" "bin\teacher.exe"
EOF
  cat > "$OUT/启动学生端.bat" <<'EOF'
@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo 天眼学生端为后台常驻程序。
echo 首次部署请以管理员身份运行：
echo   bin\student.exe -set-password -pass 你的密码
echo   bin\student.exe -install -daemon -teacher 教师IP -key 共享密钥
echo 调试运行（前台）：bin\student.exe -teacher 教师IP -name 01号机
pause
EOF
  cat > "$OUT/README-便携版.txt" <<'EOF'
天眼电子教室 · 便携版（Windows）
================================

【快速验证】双击「启动教师端.bat」即可弹出原生教师端窗口（无需浏览器、无需安装）。
若同目录带有 tianyan-shell.exe，教师端会自动使用 Qt 原生外壳，否则回退内置窗口。

【目录】
  bin\teacher.exe        教师端内核（发现/名册/命令/文件；监听 :8080 IPC 与 TCP :5555）
  bin\tianyan-shell.exe  Qt 原生外壳（可选，存在时自动启用）
  bin\student.exe        学生端（后台常驻，命令行安装）
  tianyan.ico            应用图标
  启动教师端.bat          一键启动教师端
  启动学生端.bat          学生端部署说明
  docs\                  使用文档

【教师端】
  直接双击 teacher.exe 或运行「启动教师端.bat」→ 原生窗口，左侧八项功能 + 右侧控制中心。
  参数：-http :8080 本地服务；-port 5555 学生控制端口；-headless 只跑服务；-shell 指定外壳。
  日志文件：teacher.exe 同目录下的 teacher.log（出错时查看）。

【学生端部署（需管理员）】
  bin\student.exe -set-password -pass 你的密码
  bin\student.exe -install -daemon -name 01号机 -teacher 教师IP -key 共享密钥
  调试：bin\student.exe -teacher 教师IP -name 01号机

【便携特点】
  免安装、免注册表写入、无需浏览器；拷贝整个文件夹即可在任意 Windows 64 位机器运行。
EOF
  echo "portable bundle ready: $OUT"
fi

echo "dist ready: $OUT (channel=$CHANNEL)"
