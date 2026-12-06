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
cat > "$PKG/DEBIAN/control" <<EOF
Package: tianyan-teacher
Version: ${VERSION#v}
Architecture: $DEBARCH
Maintainer: TianYan Project
Section: education
Priority: optional
Description: TianYan classroom teacher client
EOF
cat > "$PKG/usr/share/applications/tianyan-teacher.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=TianYan Teacher
Exec=/opt/tianyan/bin/teacher
Terminal=false
Categories=Education;
EOF
dpkg-deb --build --root-owner-group "$PKG" "$ROOT/dist/tianyan-teacher_${VERSION#v}_${DEBARCH}.deb"
