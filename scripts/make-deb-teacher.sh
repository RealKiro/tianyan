#!/usr/bin/env bash
# Build the Linux teacher installation package.
set -euo pipefail

DIST="${1:?usage: make-deb-teacher.sh <dist-name> <debarch>}"
DEBARCH="${2:?usage: make-deb-teacher.sh <dist-name> <debarch>}"
VERSION="${VERSION:-dev}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="$ROOT/dist/$DIST"
PKG="$ROOT/dist/pkg-tianyan-teacher-$DIST"
[ -f "$SRC/bin/teacher" ] || { echo "teacher binary not found: $SRC/bin/teacher" >&2; exit 1; }
rm -rf "$PKG"
mkdir -p "$PKG/DEBIAN" "$PKG/opt/tianyan/bin" "$PKG/usr/share/applications"
cp "$SRC/bin/teacher" "$PKG/opt/tianyan/bin/teacher"
chmod 755 "$PKG/opt/tianyan/bin/teacher"
cp "$SRC/docs/README.md" "$PKG/opt/tianyan/README.md" 2>/dev/null || true

# 只有 x86_64 的教师端是 cgo 构建、带内置窗口；其余架构（arm64 / loong64 /
# mips64el）交叉编译时 CGO_ENABLED=0，gio 的 X11 后端被排除，只能以服务模式
# 运行。必须写进包描述，否则用户装完发现没有窗口会以为包坏了。
case "$DEBARCH" in
  amd64)
    GUI_LINE="Includes the built-in native window (Gio)."
    GUI_NOTE=""
    ;;
  *)
    GUI_LINE="Service mode only: built without cgo, so there is no built-in window."
    GUI_NOTE="本包为服务模式（该架构交叉编译关闭了 cgo，无内置窗口）。
 学生控制端口 .5555 与全部命令照常可用；需要图形界面时请安装 Qt 6 外壳
 tianyan-shell，或在目标机器上用 CGO_ENABLED=1 自行编译。"
    ;;
esac

cat > "$PKG/DEBIAN/control" <<EOF
Package: tianyan-teacher
Version: ${VERSION#v}
Architecture: $DEBARCH
Maintainer: TianYan Project
Section: education
Priority: optional
Description: TianYan classroom teacher client
 $GUI_LINE
EOF

if [ -n "$GUI_NOTE" ]; then
  printf '%s\n' "$GUI_NOTE" | sed 's/^/ /' >> "$PKG/DEBIAN/control"
fi
cat > "$PKG/usr/share/applications/tianyan-teacher.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=TianYan Teacher
Exec=/opt/tianyan/bin/teacher
Terminal=false
Categories=Education;
EOF
dpkg-deb --build --root-owner-group "$PKG" "$ROOT/dist/tianyan-teacher_${VERSION#v}_${DEBARCH}.deb"
