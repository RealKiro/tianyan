# 天眼 · 电子教室（TianYan）

局域网电子教室/机房管控系统，**Go 内核 + Qt 6 原生外壳**，教师端 + 学生端双程序，GPL-3.0 开源。

**架构**：Go 进程负责课堂内核（多播发现、名册、协议、命令下发、文件收发、本地 IPC）；
界面是独立的原生外壳进程，两者通过 `127.0.0.1` 的 HTTP + WebSocket 通信。
**网页控制台已彻底移除**，`:8080` 仅作为本机 IPC 通道，不再托管任何静态页面。

**教师端界面**：Qt 6 原生窗口，布局参考极域电子教室 2026 旗舰版——顶部功能图标区、左侧八项
（学生列表 / 文件分发 / 文件提交 / 文件共享 / 策略管理 / 课程报告 / 考试 / 共享白板）、
中间学生缩略图网格（搜索/分组/排序/隐藏离线）、右侧可折叠控制中心（黑屏肃静 / 联网权限 /
键鼠控制 / 静音 / U 盘访问 / 屏幕广播 + 可拖动线性音量条）、底部状态栏。
未构建 Qt 外壳时自动回退到内置 Gio 原生窗口（仍是原生窗口，不是浏览器）。
详见 [docs/HYBRID.md](docs/HYBRID.md) 与 [desktop/README.md](desktop/README.md)。

- **教师端**：原生外壳 + Go 内核，实时监控学生屏幕、远程操控、屏幕广播/学生转播、锁屏、
  黑白名单、文件分发/提交/共享、联网权限（有线与无线同时生效）、CSV/JSON 导入导出。
- **学生端**：安装即开机自启（计划任务最高权限后台运行），灵动岛工具栏 + 系统托盘常驻图标（Shift+双击+密码进入，防破解），支持举手/发消息/交作业/请求广播（需教师批准）、黑白名单与策略豁免、断网自动锁屏还原。

### 版本通道

构建时通过 `-ldflags` 注入版本与通道，窗口标题栏与 `/api/info` 都会显示。

> ⚠️ **本项目的通道命名与业界惯例相反，请先看这张表再下载。**
> 这里的 **预览版（alpha）比测试版（beta）缺陷更少**：预览版是已经过内部回归、
> 主流程稳定、只差最后实机确认的版本；测试版反而是更前沿、改动更激进、
> 已知问题更多的版本。名字里的 alpha/beta 只是沿用内部代号，不代表成熟度递减。

| 通道 | 名称 | 成熟度 | 适合谁 | GitHub Release 标记 |
| --- | --- | --- | --- | --- |
| `alpha` | **预览版** | **缺陷最少**：主流程已验证，接近发布状态 | 想提前用上新功能、同时要求稳定的教师 | 预发布 |
| `beta` | **测试版（默认）** | 缺陷多于预览版：功能齐全但改动激进、仍在打磨 | 愿意试用并反馈问题的教师 | 预发布 |
| `stable` | 正式版 | 通过实机验证，长期不变 | 教学生产环境 | 正式版 |

按成熟度排序是 **预览版（alpha）> 测试版（beta）**，不要因为字母顺序误判。
稳定优先选 `alpha` 预览版；想尝鲜最新改动、能接受偶发问题再选 `beta` 测试版。

标签后缀优先于手动输入。版本标签格式为 `vYYYY.MM.DD-<提交号>`，可选后缀决定通道：

| 标签示例 | 解析通道 |
| --- | --- |
| `v2026.12.10-929cdc9` | 取手动输入（默认 `beta` 测试版） |
| `v2026.12.10-929cdc9-alpha` | `alpha` 预览版（更稳定） |
| `v2026.12.10-929cdc9-beta` | `beta` 测试版 |
| `v2026.12.10-929cdc9-stable` | `stable` 正式版 |

**当前所有构建默认 beta**，beta → alpha → stable 的推进由实机测试结果决定，不自动升级通道。

## 界面预览

| 教师端控制台 | 学生端灵动岛 + 工具栏 |
| --- | --- |
| ![教师端控制台](docs/preview-teacher.svg) | ![学生端小工具栏](docs/preview-student.svg) |

> 注：若 GitHub 因安全策略未内联渲染 SVG（显示为链接），可直接打开 `docs/preview-teacher.svg`、`docs/preview-student.svg` 查看，或导出为 PNG。

## 当前已实现（MVP）

| 模块 | 说明 |
| --- | --- |
| 自动发现 | 多播（224.0.0.167）自动发现学生机，上报 IP / MAC / 主机名 / 登录用户名 / 系统 / 分辨率 |
| 实时监控 | 学生机缩略图网格（默认 1 fps、360px）+ 双击全屏投屏（默认 5 fps）+ 搜索/分组筛选/排序/隐藏离线 |
| 屏幕广播 | 借鉴 Veyon Demo：教师机屏幕或**选中学生的屏幕**一键广播给全体学生；全屏置顶并拦截键盘，窗口模式置顶且不可由学生关闭；两种模式均拦截 Windows/Alt 键、Ctrl+Esc 和 Ctrl+Shift+Esc；广播期间暂停缩略图并隐藏学生工具栏；Windows 隐藏开始菜单和 Ctrl+Alt+Delete 中的关机/重启入口，Linux 使用 systemd inhibitor 阻止普通关机/重启请求；中途加入的学生自动跟上 |
| 广播审批 | 学生可通过学生端顶部小工具栏**请求广播自己的屏幕**，必须教师在控制台"广播审批"区点击【全屏广播/窗口广播】批准后才会开始，可随时拒绝或结束 |
| 灵动岛工具栏 | 教师端/学生端桌面正上方悬浮灵动岛式工具栏（圆角胶囊贴边）：默认收纳为小胶囊，鼠标悬停自动展开完整工具栏，移开后自动收回；随客户端启动自动显示。教师岛=控制台/广播/锁屏/静音/关机/重启（关机重启有确认框），其中广播按钮三态切换：未广播→全屏广播→窗口广播→保持（停止需回控制台广播弹窗），岛状态文字实时显示当前广播模式；学生岛=举手/消息（原生输入框）/作业（原生文件选择）/广播请求+状态轮播 |
| 托盘图标 | 学生端系统托盘常驻图标（冰点还原式）：普通点击/右键/双击全部无效防破解，**按住 Shift 双击 + 输入管理密码**才进入原生客户端状态窗口；与教师端断开时图标变灰 |
| 全体遥控 | Qt 打开选中学生的全屏画面，在本窗口操作鼠标/键盘/滚轮即转发到学生机（坐标按画面比例换算）；Windows 学生端注入完整，macOS 经 System Events（需辅助功能权限），Linux 经 xdotool |
| 网络影院 | 教师输入一个视频 URL，全体学生用浏览器打开同一地址；再次点击结束（Qt 原生外壳） |
| 语音广播 | 教师机麦克风经 ffmpeg 采集为 PCM 实时广播，桌面学生机用 ffplay 播放；**两端需各自安装 ffmpeg/ffplay**，未安装时界面提示且不影响其他功能。移动端学生端显示提示但不播放（Gio 无音频 API） |
| 共享白板 | 教师鼠标书写，笔迹以归一化坐标实时广播给全体学生；中途加入的学生自动补齐历史笔迹。纯 Go 渲染，Windows 用原生窗口、macOS/Linux/信创用本地 MJPEG 全屏页、移动端 Gio 画布局部绘制 |
| 远程命令 | 向选中学生下发**白名单程序**（记事本/计算器/画图/资源管理器），内核严格校验，杜绝命令注入 |
| 远程设置 | 批量下发音量、静音、联网开关、输入锁，复用既有策略通道（Qt 原生外壳） |
| 分组讨论 | 教师按在线名册轮转分组（2-16 组），组内消息经教师端中转；桌面学生端在灵动岛状态行显示，移动端学生端有独立输入框与消息列表，移动端教师端也可分组与发言 |
| 声音调节 | 控制台"声音调节"弹窗：音量滑块远程调节（0-100，未选中时对全体生效）+ 一键静音/取消静音；教师上线学生自动静音（Windows 精确控制） |
| 锁屏 | 黑屏+锁定合并为一键锁屏：全屏覆盖并拦截学生键鼠，支持自定义提示文字（默认"请保持安静"）或自定义壁纸图片（先分发到学生机再锁屏）；学生端图标/工具栏按钮离线自动置灰 |
| 开关机 | 远程关机/重启/注销；远程开机（Wake-on-LAN） |
| 打开/关闭应用/网页 | 远程打开网页/应用，或按进程名关闭应用、按窗口标题关闭网页 |
| 极域式原生界面 | Qt 6 原生外壳：顶部功能图标、左侧八项功能、学生缩略图网格、可折叠控制中心（含可拖动线性音量条）、状态栏；无 Qt 时回退内置 Gio 原生窗口 |
| 进程守护 | Windows 安装时创建自动启动的 LocalSystem 守护服务；服务检查活动控制台会话并在学生端退出后重新启动登录任务，学生端自身也会互相守护；Program Files 安装目录受系统 ACL 保护，标准账户无法替换或删除程序文件 |
| 安装/卸载保护 | 安装器强制设置管理密码；NSIS 卸载器和命令行卸载共用密码验证；修改密码需验证当前密码；安装任务、守护服务启动失败会报错，不会静默显示安装成功 |
| 共享密钥认证 | 借鉴 Veyon：两端配置同一密钥后双向挑战-应答认证，防止未授权操控或伪造学生接入 |
| VNC 兼容 | 学生端内置 RFB 3.8 VNC 服务（默认 :5900），Veyon / TightVNC / RealVNC 可直接查看并操控学生屏幕 |
| 黑白名单 | 应用进程名黑名单（自动结束）+ 内置在线游戏、小说阅读、漫画动漫、视频直播及成人内容站点域名（教师端可一键载入/编辑）+ **U 盘运行游戏侦测并强制关闭** + **按学生解除限制**（教师可对完成作业/任务的学生单独解除软件与网页限制，未选中学生时对全体生效；策略保留，恢复限制后立即重新生效） |
| 学生原生交互 | **全程无浏览器**：举手（灵动岛一键）、发消息（原生输入框）、提交作业（原生文件选择器）、请求广播（灵动岛一键）、查看客户端状态（托盘 Shift+双击+密码解锁的原生状态窗口）；所有数据经学生端↔教师端 TCP 通道直传 |
| 文件收发 | 教师批量发送文件到学生机；学生提交作业上传到教师机 |
| 数据导入导出 | CSV / JSON 导入导出（学生姓名、IP、MAC、分组、编号） |
| 联网管控 | 按学生开关外网：**有线与无线链路同时生效**（Windows `netsh`、Linux `iptables`、macOS `pf`），保留局域网、多播与教师地址，学生端无法自行绕过；策略随连接下发（`net{allow,keep}`），重连后自动恢复 |
| 断网防护 | 学生拔掉教师连接实际使用的网线：检测到该网卡链路断开后自动锁屏（全黑背景+**红色警告文字**，键鼠无效），**不重启系统**；须该链路恢复且教师 TCP 连接重建后才自动解除（`-netdown-lock` 默认开）。软件无法阻止拔实体网线，也无法抵御长按电源键等硬件强制断电。其他失联时客户端持续重连；`-reboot-on-offline` 默认关闭 |
| 资源占用 | 默认将学生缩略图降为 1 fps/360px，学生全屏回传和教师广播默认 5 fps/JPEG 质量 55；画面缩放使用较低 CPU 的双线性算法。可用教师端 `-demo-fps`、`-demo-width`、`-demo-quality` 按教室机器和网络调整 |
| CI/CD | GitHub Actions 三套流水线：**CI**（gofmt + vet + test + build，Windows/Linux/macOS 三平台原生 runner；另含 loong64/mips64le 等五目标交叉编译守卫与移动端模块校验）、**Desktop Shell**（Qt 6 外壳三平台编译链接）、**Release**（`v*` 标签构建全平台安装包 + `windeployqt` 部署 Qt 运行库）；Gitee Go：Go 1.27 测试/交叉编译 + `v*` 标签 Linux amd64/arm64 便携包及 Gitee Release |

## 目录结构

```
cmd/teacher          教师端入口（-headless 只跑内核，界面交给外壳）
cmd/student          学生端入口
desktop              Qt 6 原生外壳（教师端窗口，CMake 工程 + Windows 资源）
internal/protocol    帧封装 + 消息协议（含 net{allow,keep} 联网策略命令）
internal/discovery   UDP 多播自动发现
internal/capture     屏幕采集（JPEG）
internal/gui         内置 Gio 原生窗口（外壳缺失时的兜底界面）
internal/display     学生端广播显示窗口（全屏/窗口，Win32 原生实现）
internal/dock        灵动岛悬浮工具栏（悬停展开/自动收回，Win32 原生实现）
internal/tray        学生端托盘常驻图标（Shift+双击+密码进入，Win32 原生实现）
internal/netinfo     有线/无线链路枚举与摘要（过滤 VMware/Docker/Hyper-V/Tailscale）
internal/netctl      网络权限管控（Windows netsh / Linux iptables / macOS pf）
internal/version     版本号与发布通道（alpha/beta/stable，默认 beta）
internal/control     系统控制（键鼠/音量/黑屏/开关机/打开；按平台分文件）
internal/block       黑白名单 + 网站 hosts 屏蔽 + U盘游戏侦测
internal/transfer    分块文件传输
internal/student     学生端客户端
internal/teacher     教师端服务端 + Hub + 本地 IPC
mobile/go            移动端（Gio，教师端/学生端同源，gogio 构建）
packaging/windows    NSIS 安装脚本（学生端 / 教师端 / 双端合一）
scripts              dist.sh 组装目录、make-deb.sh 打 deb、build-shell.ps1 建 Qt 外壳、genicon 生成图标
assets/icons         多尺寸 ICO/PNG 与 Windows 资源 syso（已提交，CI 不需 rcedit）
docs                 HYBRID 架构说明、界面预览 SVG、Release 说明模板
```

## 构建与运行

```bash
# 教师端（默认拉起同目录的 tianyan-shell；找不到时回退内置 Gio 原生窗口）
go run ./cmd/teacher -http :8080 -port 5555

# 只跑课堂内核，界面交给外部原生外壳（无头部署 / 远程接管）
go run ./cmd/teacher -headless -http :8080 -port 5555

# 指定外壳可执行文件
go run ./cmd/teacher -shell ./tianyan-shell

# 构建 Qt 6 外壳（Windows 一键脚本：自动装 Qt6 + CMake + Ninja）
powershell -ExecutionPolicy Bypass -File scripts/build-shell.ps1

# 打便携包（自动注入版本与通道，产物在 dist/<name>/）
VERSION=v2026.12.10-929cdc9 CHANNEL=beta bash scripts/dist.sh windows-amd64 windows
# 双击 dist/windows-amd64/启动教师端.bat 即可；免安装、无需注册表。

# 屏幕广播调优（默认 5fps / 最大宽 1280 / 质量 55；局域网条件好可调高）
# go run ./cmd/teacher -demo-fps 8 -demo-width 1600 -demo-quality 60

# 学生端（留空 -teacher 则自动发现教师机）
go run ./cmd/student -teacher 192.168.1.10 -name 01号机 -group 第一组

# 安全部署：两端加同一 -key 启用共享密钥双向认证（留空则不认证）
# go run ./cmd/teacher -key 你的密钥
# go run ./cmd/student -key 你的密钥

# 学生端小工具栏
# Windows 学生端启动后会自动显示原生灵动岛工具栏，无需任何浏览器参与。
# 学生端只主动连接教师端控制端口（默认 TCP 5555）；5600 未提供本地 HTTP 服务。
```

**教师端参数**：`-headless`（只跑内核）、`-shell <路径>`（指定外壳）、`-name`（教师机名称）、`-port 5555`（学生控制端口）、`-http :8080`（本机 IPC 地址）、`-data`（数据/接收作业目录）、`-key`（共享密钥）、`-demo-fps 5` / `-demo-width 1280` / `-demo-quality 55`（屏幕广播默认低带宽参数，学生屏幕转播同样 5fps / 质量 55）。

**学生端参数**：`-id 编号`、`-group 分组`、`-port 5555`、`-data`、`-key`、`-auto-mute`（教师上线自动静音，默认开）、`-vnc-port 5900`（VNC 兼容端口，0=关闭）、`-netdown-lock`（网线拔断自动锁屏，默认开）、`-netdown-timeout 3s`、`-offline-timeout 30s`、`-reconnect-restart 5m`（重连失败超时后重启客户端，0=禁用）、`-reboot-on-offline`（断网倒计时重启，默认关）、`-no-toolbar`（隐藏灵动岛）、`-no-tray`（隐藏托盘图标）、`-deny-features broadcast`（禁用广播接收）、`-deny-features screen`（禁用锁屏）。

> 停靠工具栏仅 Windows 提供（macOS/Linux 自动跳过）。

### 学生端安装与卸载（开机自启 / 防退出 / 防卸载）

- **标准安装（推荐，管理员身份运行一次即可）**：
  ```bash
  student -set-password
  student -install -daemon -name 01号机 -teacher 教师IP -key 共享密钥
  ```
  效果：注册当前交互用户登录时运行的最高可用权限后台计划任务，并在安装后立即启动；自动启动的 LocalSystem 守护服务和双进程守护会在客户端退出后重新拉起。后续该用户开机登录无需手动启动客户端。Windows NSIS 安装器会交互设置管理密码；手动部署需先设置密码，再以管理员身份执行安装命令。
- 首次设置密码：`student -set-password`（或脚本化 `student -set-password -pass 密码`）；已经设置过密码时，修改密码还需提供 `-current-pass 旧密码`。
- 手动前台运行（调试用）：`student -teacher 教师IP -name 01号机`；`-daemon` 启用进程守护，`-reboot-after 3` 表示守护检测到连续退出 3 次后自动重启系统。
- 卸载必须验证密码：`student -uninstall`（或 `student -uninstall -pass 密码`），Windows NSIS 卸载器也会先要求密码；密码错误会拒绝卸载。卸载会先停止并删除 SYSTEM 守护服务，再移除开机自启计划任务、恢复 hosts 屏蔽并删除配置。该保护针对标准学生账户；拥有本机管理员权限的人仍可通过系统管理权限更改服务或卸载软件。
- 旧式全功能服务安装 `student -service install` 仍可用，但服务运行于 Session 0，无法看到用户桌面（屏幕采集/键鼠管控/工具栏受限）；标准安装使用独立 SYSTEM 守护服务保护交互用户会话中的计划任务。

## 平台支持与安装包

推送 `v*` 标签时 CI 自动构建全部安装包并发布到 GitHub Release：

| 平台 | 标准格式安装包 | 功能状态 |
| --- | --- | --- |
| Windows amd64 | **exe 安装程序**（NSIS：学生端装完自动注册开机自启计划任务；教师端含 Qt 外壳 + `windeployqt` 运行库 + 开始菜单/桌面快捷方式）+ 便携 zip | 功能最完整 |
| Linux amd64/arm64（含 UOS 统信、麒麟） | **deb**（含 `/etc/xdg/autostart` 登录自启 + systemd 单元）+ tar.gz | 静态编译免 glibc 依赖；以普通用户运行时执行该账户的应用黑白名单（root 启动时为安全起见跳过应用处理）；hosts + Chromium/Chrome/Edge 浏览器策略支持网站黑白名单（需 root）；X11 下屏幕尺寸/键鼠注入依赖 xdotool，音量依赖 pactl，会话锁屏依赖 loginctl 与桌面锁屏器；广播窗口和系统级输入锁定待完善 |
| 国产信创 Linux：x86_64、ARM64、LoongArch64、MIPS64LE | tar.gz；UOS/麒麟提供 deb | 覆盖常见飞腾/鲲鹏/海光/兆芯/龙芯 Linux 环境的 Go 架构构建；普通用户运行时应用黑白名单基于该用户进程；LoongArch/MIPS 不提供屏幕采集；openEuler 等 RPM 系发行版可用 tar.gz，尚无 RPM 安装包 |
| macOS amd64 (Intel) / arm64 (Apple Silicon) | **dmg**（拖拽安装，含教师端 + 学生端 .app，ad-hoc 签名） | 普通用户运行时应用黑白名单按该账户进程执行；root 启动时跳过应用处理；网站黑名单使用 hosts（需管理员权限），浏览器白名单策略待适配；音量/开关机/打开应用可用；屏幕采集原生编译，输入注入/锁屏/广播窗口待完善 |
| Android 平板/手机 | **tianyan-android-unsigned.zip**（`student.apk` + `teacher.apk`，统一不签名） | 原生 Gio 界面，教师端与学生端同源；教师端可接管名册/举手/锁屏/消息/演示，学生端可连接/举手/发消息/请求广播 |
| HarmonyOS 平板 | — | 暂无原生 HAP 客户端；HarmonyOS NEXT 不能直接安装通用 Android APK |

> 首次运行 macOS 包：右键 → 打开（绕过 Gatekeeper），或安装后执行 `xattr -cr /Applications/TianYan-*.app`。

移动端上课：手机/平板安装 APK 后，学生端填写教师机局域网 IP（默认 `5555`）即可接入；教师端则在本机监听 `5555`，桌面学生端也能连它，可以「手机教师 + 桌面学生」混合组课。两个角色由同一份代码通过 `-role student|teacher` 切换（另有 `-port`、`-ip`、`-name`、`-key` 参数），**统一发布不签名版本**：Android 未签名包在部分系统会被拒绝安装，需自行 `apksigner` 签名；iOS 需自签或用 Xcode 重签后真机安装。

鸿蒙原生应用需使用 ArkTS/ArkUI 构建 HAP；当前项目没有该原生前端。HarmonyOS NEXT 已不再提供通用 Android APK 兼容层，不能把 Android APK 当作鸿蒙适配方案。[华为 HarmonyOS 开发文档](https://developer.huawei.com/consumer/en/harmonyos/develop/)

**iOS / iPadOS 提供未签名 .app**（`tianyan-ios-unsigned.zip`，教师端 + 学生端）：真机安装需自签；系统沙箱仍限制屏幕采集与键鼠注入，移动端以名册/广播/消息类能力为主。

CI 说明：GitHub 工作流位于 `.github/workflows/`——`ci.yml` 在 Windows / Linux 上跑 gofmt / vet / build 与单元测试（只跑确有测试文件的包），并有 loong64 / mips64le 等五目标交叉编译守卫与移动端模块校验；`desktop.yml` 单独编译 Qt 6 外壳；`release.yml` 在 `v*` 标签时构建全平台安装包并发布。

> **macOS 作业默认不参与**：GitHub 公共 macOS runner 供给不足时作业会分配不到机器（`runner_name` 为空、无任何步骤日志），15 分钟后被系统取消，且 `cancelled` 不受 `continue-on-error` 保护。需要 macOS 验证时，在仓库 Settings → Secrets and variables → Actions → Variables 添加 `MACOS_CI=true` 再手动触发工作流。
>
> **Windows 不跑 `go test`**：同一批测试包在 Linux/macOS 上 2 秒完成，在 Windows runner 上却会挂住 20 分钟以上不返回（`go vet` 44 秒、`go build` 3 秒均正常，说明编译无问题，是测试进程在该环境起不来）。Windows 侧改由 `go vet` + `go build` + 交叉编译守卫的 `GOOS=windows` 全目标构建覆盖。

Gitee Go 工作流位于 `.workflow/`，需在 Gitee 仓库启用 Gitee Go 并导入 `ci.yml`、`release.yml`；CI 安装 Go 1.27.4 后运行测试和交叉编译，标签发布提供 Linux amd64/arm64 便携包。Gitee 云端任务基于 Linux runner，不负责 Windows NSIS 安装器和 macOS DMG。

## 权限说明

- 网站 hosts 屏蔽、学生机黑屏、关机/重启需要管理员（Windows）/ root（Linux）权限。
- 广播期间的快捷键拦截属于应用层约束：窗口模式锁定 Windows/Alt 导航键及 Ctrl+Esc、Ctrl+Shift+Esc，全屏模式屏蔽键盘；Ctrl+Alt+Delete 和鼠标点击 Windows 桌面/任务栏仍由系统处理。需要更强的机房锁定时，Windows 教育版/企业版可配置 Keyboard Filter 或 Assigned Access。[Keyboard Filter 文档](https://learn.microsoft.com/en-us/windows/configuration/keyboard-filter/)
- 首次应用网站黑名单会备份原 hosts 为 `hosts.tianyan.bak`，只修改标记块内的内容，可安全移除。

## 14 项功能落地进度

1. ✅ 实时监控 + 远程操控（MVP）
2. ✅ 学生上线自动添加（自动获取 IP/MAC）
3. ✅ 极域式原生界面（Qt 6 外壳：顶部图标区 + 左侧八项 + 学生网格 + 控制中心）；⬜ 极域专有数据格式导入（当前兼容通用 CSV/JSON）
4. ✅ 应用/网页黑白名单 + 默认屏蔽游戏与视频网站 + U盘游戏侦测
5. ✅ 学生小工具栏（举手/发消息/交作业）；✅ 教师屏幕广播（全屏/窗口，借鉴 Veyon Demo）
6. ✅ 黑屏/静默 + 自定义文字
7. ✅ 教师上线自动静音 + 远程调音量
8. ✅ 投屏时强制屏蔽学生键鼠（全屏广播置顶窗口 + 低级键盘钩子拦截 Alt+Tab/Win/Alt+F4）
9. ✅ 断网防护（拔网线自动锁屏并还原，`-netdown-lock` 默认开）；⬜ 倒计时重启（`-reboot-on-offline` 需手动开启）
10. ✅ 教师发文件/收文件；✅ 学生屏幕转播给其他学生（选中学生作为广播源）
11. ✅ 远程关机/重启/远程开机/打开应用与网页
12. ⬜ 机房布局自动/手动分组 + 小组讨论倒计时/任务清单（按组投屏已可经“选中后广播”实现）
13. ✅ CSV/JSON 导入导出；⬜ 极域专有格式（需按具体导出样本逆向）
14. ⬜ 考试功能（自定义编号已支持，倒计时提醒等下一阶段）

## 本地验证

提交前建议按 CI 的口径跑一遍，可避免推到远端才发现问题：

```bash
# 格式与静态检查
gofmt -l ./cmd ./internal        # 输出为空即合格
go vet ./...

# 单元测试（-short 跳过耗时用例）
go test -short ./internal/...

# 纯 Go 交叉编译守卫（与 CI cross-compile 作业一致）
for t in "windows amd64" "linux amd64" "linux arm64" "linux loong64" "linux mips64le"; do
  set -- $t
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build ./...
done

# 移动端是独立模块，用纯 Go 目标验证 API 兼容（不需要 NDK）
cd mobile/go && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
```

Linux 上跑 `go vet` 需要先装 Gio 依赖的图形头文件（与 CI 一致）：

```bash
sudo apt-get install -y --no-install-recommends \
  libx11-dev libx11-xcb-dev libxext-dev libxfixes-dev libxcursor-dev \
  libxrandr-dev libxinerama-dev libxi-dev libxkbcommon-dev libxkbcommon-x11-dev \
  libwayland-dev libwayland-cursor0 libegl1-mesa-dev libgles2-mesa-dev \
  libgl1-mesa-dev libvulkan-dev
```

## 已知限制与未验证项

分为两类：**平台能力限制**（改不了，但已明确降级路径）与**尚未实机验证**（代码已就绪，缺一次真机确认）。

### 平台能力限制

| 项目 | 状态 |
| --- | --- |
| 信创平台教师端界面 | ⛔ arm64 / LoongArch / MIPS 交叉编译关闭 cgo，gio 的 X11 后端被排除 → 教师端以**服务模式**运行（学生端连接、命令下发全部可用，无内置窗口）。需要图形界面请用 x86_64 教师机，或装 `tianyan-shell` / 在目标机以 `CGO_ENABLED=1` 自编译 |
| LoongArch / MIPS 屏幕采集 | ⛔ 同上原因无法抓屏，仅提供名册与命令下发 |
| macOS 安装包签名 | ⛔ 未签名，首次需右键打开 |
| Android / iOS / 鸿蒙安装包 | ⛔ 统一发布未签名版本，安装前需自行签名（鸿蒙还需自签证书并绑定设备 UDID） |
| 语音广播 | ⚠️ 桌面端已实现但依赖外部工具：教师机需装 ffmpeg 采集麦克风，学生机需装 ffplay 播放 PCM。未安装时给出提示，其余功能不受影响；移动端学生端显示广播提示但不播放（Gio 无音频 API，无法纯 Go 播放 PCM） |
| 全体遥控 | ⚠️ Qt 全屏画面 + 键鼠转发已接通：Windows 学生端注入完整；Linux 依赖 `xdotool`；macOS 经 System Events，需在「系统设置 → 隐私与安全性 → 辅助功能」授予学生端权限，且注入为粗粒度（按键为原子按下、右键用 Ctrl+点击模拟） |
| 白板/广播显示（非 Windows） | ⚠️ 用本地 MJPEG + 系统浏览器全屏显示（CGO=0 下 Gio 无后端），需目标机装有浏览器；无 DISPLAY 的无头 Linux 不支持 |

### 尚未实机验证

| 项目 | 状态 |
| --- | --- |
| Qt 6 外壳（Windows / Linux） | ✅ CI 实测链接通过，安装包已随版本分发 |
| Qt 6 外壳（macOS） | ⬜ 需设 `MACOS_CI=true` 的 macOS runner 才会构建 |
| NSIS 安装包编译 | ✅ 已随 Release 分发（含 Qt 外壳与依赖 DLL） |
| Android / iOS 安装包 | ✅ Release 工作流已产出未签名包 |
| 移动端真机联调 | ⬜ 协议与桌面端同源，但未做手机↔桌面实测 |
| 共享白板学生端同步 | ✅ 笔迹归一化广播 + 纯 Go 渲染 + 中途加入自动补齐；显示覆盖 Windows 原生窗口、macOS/Linux/信创 MJPEG 全屏页、移动端 Gio 画布 |
| 分组讨论 | ✅ 协议 + 教师端中转 + 桌面学生端状态行 + 移动端分组/发言 UI，编译与单测通过；仍需一次多机真机联调 |
| 网络权限管控 | ⬜ 三平台实现已就绪（netsh / iptables / pf），未在真机教室验证策略效果 |

## 安全与合规

本工具用于**获得授权的机房/教室管理**。请在部署前告知学生并遵循当地隐私与学校规定；屏幕监控、远程控制、静音、关机等能力仅限教学场景使用。本项目按 GPL-3.0 授权。
