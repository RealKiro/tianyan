#!/usr/bin/env bash
# build-harmony.sh 在装有 DevEco Studio / HarmonyOS SDK 的机器上构建
# 天眼鸿蒙学生端 HAP（未签名）。GitHub Actions 的 release 作业通过
# self-hosted runner 调用同一个入口，本地与 CI 行为一致。
#
# Usage: scripts/build-harmony.sh [outdir]
# Env:   DEVECO_SDK_HOME   HarmonyOS SDK 路径（必需，或设 OHOS_SDK_HOME）
#        HARMONY_NODE_HOME 可选的独立 node 安装目录
#        HVIGOR_MODE       module（仅 entry，默认）| project
#
# 产物：<outdir>/tianyan-harmony-unsigned.hap
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROJECT="$ROOT/mobile/harmony"
OUTDIR="${1:-$ROOT/dist/harmony}"

log() { printf '\033[36m[harmony]\033[0m %s\n' "$*"; }
die() { printf '\033[31m[harmony] 错误：\033[0m %s\n' "$*" >&2; exit 1; }

# 1) 定位 SDK。DevEco 默认装在
#    Windows: %LOCALAPPDATA%\Huawei\Sdk
#    macOS:   ~/Library/Huawei/Sdk 或 /Applications/DevEco-Studio.app/Contents/sdk
#    Linux:   ~/Huawei/Sdk
resolve_sdk() {
  if [ -n "${DEVECO_SDK_HOME:-}" ] && [ -d "$DEVECO_SDK_HOME" ]; then
    return 0
  fi
  if [ -n "${OHOS_SDK_HOME:-}" ] && [ -d "$OHOS_SDK_HOME" ]; then
    DEVECO_SDK_HOME="$OHOS_SDK_HOME"
    return 0
  fi
  local candidates=(
    "$HOME/Library/Huawei/Sdk"
    "$HOME/Huawei/Sdk"
    "/Applications/DevEco-Studio.app/Contents/sdk"
    "${LOCALAPPDATA:-}/Huawei/Sdk"
  )
  local c
  for c in "${candidates[@]}"; do
    if [ -n "$c" ] && [ -d "$c" ]; then
      DEVECO_SDK_HOME="$c"
      return 0
    fi
  done
  return 1
}

resolve_sdk || die "找不到 HarmonyOS SDK。请安装 DevEco Studio，或显式设置 DEVECO_SDK_HOME 指向 SDK 目录。"
export DEVECO_SDK_HOME
log "SDK: $DEVECO_SDK_HOME"

# 2) node / npx：hvigor 自身是 node 包，必须有 node 才能跑。
if ! command -v npx >/dev/null 2>&1; then
  if [ -n "${HARMONY_NODE_HOME:-}" ] && [ -x "$HARMONY_NODE_HOME/bin/npx" ]; then
    export PATH="$HARMONY_NODE_HOME/bin:$PATH"
  else
    die "未找到 npx。请安装 Node.js 18+（DevEco 自带的 node 可用 HARMONY_NODE_HOME 指定）。"
  fi
fi
log "node: $(node -v 2>/dev/null || echo '未知') / npx: $(command -v npx)"

[ -d "$PROJECT" ] || die "工程目录不存在：$PROJECT"

# 3) hvigor 依赖缓存放到工程内，避免污染宿主全局目录，也便于 runner 复用。
export HVIGOR_USER_HOME="${HVIGOR_USER_HOME:-$PROJECT/.hvigor}"

cd "$PROJECT"
chmod +x hvigorw

MODE="${HVIGOR_MODE:-module}"
log "开始构建（mode=$MODE, buildMode=release, 未签名）"
./hvigorw assembleHap \
  --mode "$MODE" \
  -p product=default \
  -p buildMode=release \
  --no-daemon

# 4) 收集产物。未签名包的命名形如 entry-default-unsigned.hap，
#    signed 包在同一 outputs 目录下，这里只取 unsigned。
MAP=$(find "$PROJECT" -type f -name "*.hap" -newermt '-30 minutes' 2>/dev/null \
  | grep -v '/\.hvigor/' | head -n 1 || true)
if [ -z "$MAP" ]; then
  MAP=$(find "$PROJECT" -type f -name "*-unsigned.hap" -path '*outputs*' 2>/dev/null | head -n 1 || true)
fi
[ -n "$MAP" ] || die "构建结束但没找到 .hap 产物。请检查 hvigor 输出日志。"

mkdir -p "$OUTDIR"
TARGET="$OUTDIR/tianyan-harmony-unsigned.hap"
cp "$MAP" "$TARGET"
log "产物：$TARGET ($(du -h "$TARGET" | cut -f1))"

cat <<'EOF'

注意：该 HAP 未签名，HarmonyOS NEXT 设备无法直接安装。
  1) 在 DevEco Studio 中打开 mobile/harmony
  2) File → Project Structure → Signing Configs → 勾选 Automatically generate signature
  3) 重新 Build Hap(s)，或将产出的 .p7b/.cer/.p12 配到 CI 的 signingConfigs
调试证书绑定设备 UDID，正式发布还需华为审核过的发布证书。
EOF
