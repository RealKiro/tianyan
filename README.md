# 天眼 · 电子教室（TianYan）

局域网电子教室/机房管控系统，Go 实现，教师端 + 学生端双程序，GPL-3.0 开源。界面采用 Apple 设计语言（毛玻璃标题栏、胶囊按钮、圆角卡片、灵动岛工具栏）。

- **教师端**：内置 Web 控制台（苹果风），实时监控学生屏幕、远程操控、屏幕广播/学生转播、锁屏、黑白名单、收发文件、广播审批、CSV/JSON 导入导出；顶部灵动岛快捷工具栏（关机/重启带确认框）。
- **学生端**：安装即开机自启（计划任务最高权限后台运行），灵动岛工具栏 + 系统托盘常驻图标（Shift+双击+密码进入，防破解），支持举手/发消息/交作业/请求广播（需教师批准）、黑白名单与策略豁免、断网自动锁屏还原。

## 界面预览

| 教师端控制台 | 学生端灵动岛 + 工具栏 |
| --- | --- |
| ![教师端控制台](docs/preview-teacher.svg) | ![学生端小工具栏](docs/preview-student.svg) |

> 注：若 GitHub 因安全策略未内联渲染 SVG（显示为链接），可直接打开 `docs/preview-teacher.svg`、`docs/preview-student.svg` 查看，或导出为 PNG。

## 当前已实现（MVP）

| 模块 | 说明 |
| --- | --- |
| 自动发现 | 多播（224.0.0.167）自动发现学生机，上报 IP / MAC / 主机名 / 登录用户名 / 系统 / 分辨率 |
| 实时监控 | 学生机缩略图网格（2 fps）+ 双击全屏投屏（10 fps 原分辨率）+ 搜索/分组筛选/排序/隐藏离线 |
| 屏幕广播 | 借鉴 Veyon Demo：教师机屏幕或**选中学生的屏幕**一键广播给全体学生；全屏置顶并拦截键盘，窗口模式置顶且不可由学生关闭；两种模式均拦截 Windows/Alt 键、Ctrl+Esc 和 Ctrl+Shift+Esc；广播期间缩略图监控自动暂停以让出带宽；中途加入的学生自动跟上 |
| 广播审批 | 学生可通过学生端顶部小工具栏或网页工具栏**请求广播自己的屏幕**，必须教师在控制台"广播审批"区点击【全屏广播/窗口广播】批准后才会开始，可随时拒绝或结束 |
| 灵动岛工具栏 | 教师端/学生端桌面正上方悬浮灵动岛式工具栏（圆角胶囊贴边）：默认收纳为小胶囊，鼠标悬停自动展开完整工具栏，移开后自动收回；随客户端启动自动显示。教师岛=控制台/广播/锁屏/静音/关机/重启（关机重启有确认框），其中广播按钮三态切换：未广播→全屏广播→窗口广播→保持（停止需回控制台广播弹窗），岛状态文字实时显示当前广播模式；学生岛=举手/消息（原生输入框）/作业（原生文件选择）/广播请求+状态轮播 |
| 托盘图标 | 学生端系统托盘常驻图标（冰点还原式）：普通点击/右键/双击全部无效防破解，**按住 Shift 双击 + 输入管理密码**才进入原生客户端状态窗口；与教师端断开时图标变灰 |
| 远程操控 | 全屏视图内键鼠转发（移动/点击/滚轮/键盘），可一键开启/关闭控制 |
| 声音调节 | 控制台"声音调节"弹窗：音量滑块远程调节（0-100，未选中时对全体生效）+ 一键静音/取消静音；教师上线学生自动静音（Windows 精确控制） |
| 锁屏 | 黑屏+锁定合并为一键锁屏：全屏覆盖并拦截学生键鼠，支持自定义提示文字（默认"请保持安静"）或自定义壁纸图片（先分发到学生机再锁屏）；学生端图标/工具栏按钮离线自动置灰 |
| 开关机 | 远程关机/重启/注销；远程开机（Wake-on-LAN） |
| 打开/关闭应用/网页 | 远程打开网页/应用，或按进程名关闭应用、按窗口标题关闭网页 |
| 苹果风格教师界面 | 半透明标题栏、圆角卡片、柔和阴影与系统字体；保留极域式菜单栏、分组工具栏、学生列表、屏幕网格、消息面板和状态栏 |
| 进程守护 | `student -install` 一次安装：开机自动后台运行（计划任务，最高权限、无窗口）+ **双进程互守**（守护进程监视客户端、客户端反向监视守护进程，任一被任务管理器结束立即互相拉起；学生端进程以最高权限运行，普通权限无法在任务管理器结束）+ 被强制退出后自动重启并**重新评估锁屏状态**，可设连续退出后重启系统 |
| 安装/卸载保护 | 安装时设置卸载密码，卸载必须输入正确密码 |
| 共享密钥认证 | 借鉴 Veyon：两端配置同一密钥后双向挑战-应答认证，防止未授权操控或伪造学生接入 |
| VNC 兼容 | 学生端内置 RFB 3.8 VNC 服务（默认 :5900），Veyon / TightVNC / RealVNC 可直接查看并操控学生屏幕 |
| 黑白名单 | 应用进程名黑名单（自动结束）+ 内置宝可梦、Minecraft、小游戏门户、视频/直播及成人内容网站域名黑名单（教师端可一键载入/编辑）+ **U 盘运行游戏侦测并强制关闭** + **按学生解除限制**（教师可对完成作业/任务的学生单独解除软件与网页限制，未选中学生时对全体生效；策略保留，恢复限制后立即重新生效） |
| 学生原生交互 | **全程无浏览器**：举手（灵动岛一键）、发消息（原生输入框）、提交作业（原生文件选择器）、请求广播（灵动岛一键）、查看客户端状态（托盘 Shift+双击+密码解锁的原生状态窗口）；所有数据经学生端↔教师端 TCP 通道直传 |
| 文件收发 | 教师批量发送文件到学生机；学生提交作业上传到教师机 |
| 数据导入导出 | CSV / JSON 导入导出（学生姓名、IP、MAC、分组、编号） |
| 断网防护 | 学生故意拔网线：自动锁屏（全黑背景+**红色警告文字**，键鼠无效），**不重启系统**；锁屏持续到网线恢复**且**教师端连接重建成功才自动解除（`-netdown-lock` 默认开）。其他失联（教师机关闭/网络故障）：客户端自动持续重连，重连失败超过 5 分钟（`-reconnect-restart`）自动重启客户端进程重建后台连接；另有可选 `-reboot-on-offline`（TCP 半死检测倒计时重启系统，默认关） |
| CI/CD | GitHub Actions：三平台原生测试 + 全目标交叉编译守卫 + `v*` 标签多平台安装包及 GitHub Release；Gitee Go：Go 1.27 测试/交叉编译 + `v*` 标签 Linux amd64/arm64 便携包及 Gitee Release |

## 目录结构

```
cmd/teacher          教师端入口
cmd/student          学生端入口
internal/protocol    帧封装 + 消息协议
internal/discovery   UDP 多播自动发现
internal/capture     屏幕采集（JPEG）
internal/display     学生端广播显示窗口（全屏/窗口，Win32 原生实现）
internal/dock        灵动岛悬浮工具栏（悬停展开/自动收回，Win32 原生实现）
internal/tray        学生端托盘常驻图标（Shift+双击+密码进入，Win32 原生实现）
scripts              CI 打包脚本（dist.sh 组装目录 / make-deb.sh deb 构建）
internal/control     系统控制（键鼠/音量/黑屏/开关机/打开；按平台分文件）
internal/block       黑白名单 + 网站 hosts 屏蔽 + U盘游戏侦测
internal/transfer    分块文件传输
internal/student     学生端客户端
internal/teacher     教师端服务端 + Hub + Web 控制台
web                  教师端 Web 控制台（内嵌）
```

## 构建与运行

```bash
# 教师端（默认控制台 http://localhost:8080，学生控制端口 5555）
go run ./cmd/teacher -http :8080 -port 5555

# 屏幕广播调优（默认 8fps / 最大宽 1600 / 质量 60；百兆局域网建议降低）
# go run ./cmd/teacher -demo-fps 5 -demo-width 1280

# 学生端（留空 -teacher 则自动发现教师机）
go run ./cmd/student -teacher 192.168.1.10 -name 01号机 -group 第一组

# 安全部署：两端加同一 -key 启用共享密钥双向认证（留空则不认证）
# go run ./cmd/teacher -key 你的密钥
# go run ./cmd/student -key 你的密钥

# 学生端小工具栏
# 打开 http://127.0.0.1:5600
```

常用教师端参数：`-demo-fps 8`、`-demo-width 1600`、`-demo-quality 60`（教师屏幕广播的帧率与画质，学生屏幕转播恒为该学生全帧 10 fps）、`-no-toolbar`（隐藏顶部快捷工具栏）。

常用学生端参数：`-id 编号`、`-group 分组`、`-auto-mute`（教师上线自动静音，默认开）、`-reboot-on-offline`（断网倒计时重启，默认关）、`-offline-timeout 30s`、`-vnc-port 5900`（VNC 兼容端口，0=关闭）、`-no-toolbar`（隐藏顶部常驻小工具栏）、`-deny-features broadcast`（禁用屏幕广播接收）、`-deny-features screen`（禁用锁屏）。

> 停靠工具栏仅 Windows 提供（macOS/Linux 自动跳过）。

### 学生端安装与卸载（开机自启 / 防退出 / 防卸载）

- **标准安装（推荐，管理员身份运行一次即可）**：
  ```bash
  student -install -daemon -name 01号机 -teacher 教师IP -key 共享密钥
  ```
  效果：注册开机自动启动计划任务（用户登录时以最高权限在后台运行，无控制台窗口）+ 启用进程守护（被强制退出自动重启）。屏幕采集、键鼠管控、hosts 网页屏蔽、顶部小工具栏全部生效，无需手动启动客户端。
- 安装后设置卸载密码：`student -set-password`（或脚本化 `student -set-password -pass 密码`）。
- 手动前台运行（调试用）：`student -teacher 教师IP -name 01号机`；`-daemon` 启用进程守护，`-reboot-after 3` 表示守护检测到连续退出 3 次后自动重启系统。
- 卸载必须验证密码：`student -uninstall`（或 `student -uninstall -pass 密码`），密码错误会拒绝卸载。卸载会停止守护、移除开机自启计划任务、恢复 hosts 屏蔽并删除配置。
- 旧式服务安装 `student -service install` 仍可用（以 SYSTEM 开机自启），但 Windows 服务运行于 Session 0，无法看到用户桌面（屏幕采集/键鼠管控/工具栏受限），因此推荐使用上面的 `-install` 计划任务方式。

## 平台支持与安装包

推送 `v*` 标签时 CI 自动构建全部安装包并发布到 GitHub Release：

| 平台 | 标准格式安装包 | 功能状态 |
| --- | --- | --- |
| Windows amd64 | **exe 安装程序**（NSIS：学生端装完自动注册开机自启计划任务；教师端含开始菜单/桌面快捷方式）+ 便携 zip | 功能最完整 |
| Linux amd64/arm64（含 UOS 统信、麒麟） | **deb**（含 `/etc/xdg/autostart` 登录自启 + systemd 单元）+ tar.gz | 静态编译免 glibc 依赖；屏幕监控广播可用（X11），键鼠注入/锁屏待完善 |
| 国产信创 Linux：x86_64、ARM64、LoongArch64、MIPS64LE | tar.gz；UOS/麒麟提供 deb | 覆盖常见飞腾/鲲鹏/海光/兆芯/龙芯 Linux 环境的 Go 架构构建；LoongArch/MIPS 不提供屏幕采集；openEuler 等 RPM 系发行版可用 tar.gz，尚无 RPM 安装包 |
| macOS amd64 (Intel) / arm64 (Apple Silicon) | **dmg**（拖拽安装，含教师端 + 学生端 .app，ad-hoc 签名） | 音量/开关机/打开应用可用；屏幕采集原生编译 |
| Android 平板 | 浏览器访问教师端控制台 | 已适配触控监控/远程点击；尚无可部署的原生学生端 |
| HarmonyOS 平板 | 浏览器访问教师端控制台 | 暂无原生 HAP 客户端；HarmonyOS NEXT 不能直接安装通用 Android APK |

> 首次运行 macOS 包：右键 → 打开（绕过 Gatekeeper），或安装后执行 `xattr -cr /Applications/TianYan-*.app`。

平板上课：先在教师电脑运行 `teacher`，在同一局域网的 Android/HarmonyOS 平板浏览器打开 `http://教师电脑IP:8080`。教师电脑防火墙需允许 TCP 8080；学生控制端仍由教师电脑通过 TCP 5555 连接。全屏远程操作支持触控点击/拖动，键盘输入需连接实体键盘。平板浏览器是教师控制台，不代表已提供原生学生端 APK/HAP。

鸿蒙原生应用需使用 ArkTS/ArkUI 构建 HAP；当前项目没有该原生前端。HarmonyOS NEXT 已不再提供通用 Android APK 兼容层，不能把 Android APK 当作鸿蒙适配方案。[华为 HarmonyOS 开发文档](https://developer.huawei.com/consumer/en/harmonyos/develop/)

**iOS / iPadOS 暂不提供安装包**：iPad 需要 App Store 签名分发，且系统沙箱限制屏幕采集与键鼠注入。

CI 说明：GitHub 工作流位于 `.github/workflows/`，在 Windows/Linux/macOS 原生 runner 上执行 vet、测试与构建，并守卫 loong64/mips64le 等交叉编译目标；推送 `v*` 标签会构建并发布已提供的桌面平台安装包。Gitee Go 工作流位于 `.workflow/`，需在 Gitee 仓库启用 Gitee Go 并导入 `ci.yml`、`release.yml`；CI 安装 Go 1.27.4 后运行测试和交叉编译，标签发布提供 Linux amd64/arm64 便携包。Gitee 云端任务基于 Linux runner，不负责 Windows NSIS 安装器和 macOS DMG。

## 权限说明

- 网站 hosts 屏蔽、学生机黑屏、关机/重启需要管理员（Windows）/ root（Linux）权限。
- 广播期间的快捷键拦截属于应用层约束：窗口模式锁定 Windows/Alt 导航键及 Ctrl+Esc、Ctrl+Shift+Esc，全屏模式屏蔽键盘；Ctrl+Alt+Delete 和鼠标点击 Windows 桌面/任务栏仍由系统处理。需要更强的机房锁定时，Windows 教育版/企业版可配置 Keyboard Filter 或 Assigned Access。[Keyboard Filter 文档](https://learn.microsoft.com/en-us/windows/configuration/keyboard-filter/)
- 首次应用网站黑名单会备份原 hosts 为 `hosts.tianyan.bak`，只修改标记块内的内容，可安全移除。

## 14 项功能落地进度

1. ✅ 实时监控 + 远程操控（MVP）
2. ✅ 学生上线自动添加（自动获取 IP/MAC）
3. ⬜ 极域界面复刻（当前为极域风格的 Web 控制台，待细化）；⬜ 极域专有数据格式导入（当前兼容通用 CSV/JSON）
4. ✅ 应用/网页黑白名单 + 默认屏蔽游戏与视频网站 + U盘游戏侦测
5. ✅ 学生小工具栏（举手/发消息/交作业）；✅ 教师屏幕广播（全屏/窗口，借鉴 Veyon Demo）
6. ✅ 黑屏/静默 + 自定义文字
7. ✅ 教师上线自动静音 + 远程调音量
8. ✅ 投屏时强制屏蔽学生键鼠（全屏广播置顶窗口 + 低级键盘钩子拦截 Alt+Tab/Win/Alt+F4）
9. ✅ 断网倒计时重启还原（`-reboot-on-offline`）
10. ✅ 教师发文件/收文件；✅ 学生屏幕转播给其他学生（选中学生作为广播源）
11. ✅ 远程关机/重启/远程开机/打开应用与网页
12. ⬜ 机房布局自动/手动分组 + 小组讨论倒计时/任务清单（按组投屏已可经“选中后广播”实现）
13. ✅ CSV/JSON 导入导出；⬜ 极域专有格式（需按具体导出样本逆向）
14. ⬜ 考试功能（自定义编号已支持，倒计时提醒等下一阶段）

## 安全与合规

本工具用于**获得授权的机房/教室管理**。请在部署前告知学生并遵循当地隐私与学校规定；屏幕监控、远程控制、静音、关机等能力仅限教学场景使用。本项目按 GPL-3.0 授权。
