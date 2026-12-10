# 鸿蒙 HAP 的自动化发版

天眼鸿蒙学生端（`mobile/harmony/`，ArkTS/ArkUI）的自动构建走**自托管 runner**。
本文说明为什么公共 runner 不行、怎么配、怎么开、怎么排查。

## 为什么不能用 GitHub 公共 runner

| 依赖 | 公共 runner 的状况 |
|---|---|
| DevEco Studio / HarmonyOS SDK | 需登录华为开发者账号同意 EULA 才能下载，无公开 CDN、无 apt/brew 源、无官方 Docker 镜像 |
| SDK 体积 | 10 GB+，仅下载就超过作业时限，且缓存不可行 |
| hvigor 首次运行 | 需从华为 npm registry 拉 `@ohos/hvigor`，公共 runner 偶发被限流 |
| 授权合规 | EULA 不允许在第三方 CI 上分发 SDK |

结论：`ubuntu-latest` / `windows-latest` 上装不出鸿蒙编译环境。只有两条路——
自托管 runner，或华为云 CodeArts Build（应用侧另行配置，不在本仓库范围内）。

另外，**即使构建成功，未签名 HAP 也装不上真机**。HarmonyOS NEXT 强制签名校验，
调试证书绑定设备 UDID，发布证书需华为审核。所以「不签名版本」在鸿蒙这里只是
给开发者拿到 DevEco 里重新签名的中间产物。

## 一次性准备

### 1. 机器要求

- 一台可常开、能访问 GitHub 的 Windows 10/11、macOS 12+ 或 Ubuntu 20.04+ 机器
- 磁盘 ≥ 40 GB（SDK + 构建缓存）
- 安装 **DevEco Studio 5.0**（安装时勾选 HarmonyOS SDK，`compatibleSdkVersion` 为 `5.0.0(12)` 对应 API 12）
- 安装 **Node.js 18+**（DevEco 自带 node 在 `…/DevEco-Studio/tools/node`，可加进 PATH）
- 安装 **git**；Windows 额外需要 Git Bash（Actions 的 `shell: bash` 依赖它）

### 2. 验证本地能出包

```bash
# Windows 用 Git Bash，macOS/Linux 用默认 shell
export DEVECO_SDK_HOME="/c/Users/<you>/AppData/Local/Huawei/Sdk"   # 换成实际路径
scripts/build-harmony.sh
```

成功时最后打印 `产物：dist/harmony/tianyan-harmony-unsigned.hap`。
SDK 路径不确定时，脚本会依次尝试 `~/Huawei/Sdk`、`~/Library/Huawei/Sdk`、
`/Applications/DevEco-Studio.app/Contents/sdk`、`%LOCALAPPDATA%\Huawei\Sdk`。

### 3. 注册为 GitHub Actions runner

仓库 → Settings → Actions → Runners → **New self-hosted runner**，按页面给的命令执行，
最后一步加标签：

```bash
./config.sh --url https://github.com/<owner>/tianyan --token <TOKEN> --labels harmony --name harmony-builder
./run.sh          # 前台试跑，确认 Online
```

生产环境建议注册为系统服务，避免机器重启后 runner 掉线：

```bash
sudo ./svc.sh install && sudo ./svc.sh start     # Linux/macOS
.\svc.cmd install                                  # Windows（管理员 PowerShell）
.\svc.cmd start
```

runner 需要能读 `DEVECO_SDK_HOME`。系统服务不会继承你交互式 shell 的环境变量，
所以 **推荐把 SDK 路径写进 runner 目录下的 `.env`**：

```
DEVECO_SDK_HOME=C:\Users\you\AppData\Local\Huawei\Sdk
```

### 4. 打开开关

仓库 → Settings → Secrets and variables → Actions → **Variables** → New variable：

| 名称 | 值 |
|---|---|
| `HARMONY_CI` | `true` |

## 为什么默认是关的

`build_harmony` 的 `runs-on: [self-hosted, harmony]` 在取不到匹配 runner 时会**一直
queued**，而 `timeout-minutes` 从「分配到机器」才开始计时——也就是说它不会超时，
反而会把 `needs` 它的 `release` 作业一起卡死，整轮发版永远不结束。

所以约定：

- **默认不设 `HARMONY_CI`**，作业 skipped，发版不受影响
- 只在 runner 确认 Online 时置 `true`
- runner 长期离线时记得把变量删掉，否则下一次发版会挂住

## 发版行为

`HARMONY_CI=true` 且 runner 在线时，打 tag 或手动触发 Release 会：

1. 在 runner 上执行 `scripts/build-harmony.sh dist/harmony`
2. 上传 artifact `pkg-harmony`
3. `release` 作业的 Collect 步骤按 `*.hap` 收进 Release，并写入 `SHA256SUMS.txt`

鸿蒙作业失败或缺席都不阻断桌面/Android 的发布（`if:` 里显式允许 `failure`/`skipped`）。

## 排查

| 现象 | 原因 | 处理 |
|---|---|---|
| 作业永远 queued | 无匹配 runner，或 `HARMONY_CI` 开着但机器离线 | `./run.sh` 确认 Online；或删掉变量 |
| `找不到 HarmonyOS SDK` | 服务模式没继承环境变量 | 在 runner 目录 `.env` 写 `DEVECO_SDK_HOME` |
| `hvigorw: Permission denied` | 检出丢了执行位 | 脚本已 `chmod +x`，确认用 `scripts/build-harmony.sh` 而非直接跑 `hvigorw` |
| `Cannot find module @ohos/hvigor` | 网络或 registry 不通 | `npm config set @ohos:registry https://repo.huaweicloud.com/repository/npm/` |
| 没找到 `.hap` 产物 | `signingConfigs` 为空却引用了签名配置 | 确认 `build-profile.json5` 的 product 里**没有** `signingConfig` 字段 |
| `signingConfig default not found` | 同上 | 同上（2026-12 已修，未签名构建必须省略该字段） |
