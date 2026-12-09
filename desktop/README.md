# 天眼电子教室 · 原生外壳（Qt 6）

极域 2026 布局的教师端外壳。只负责界面与本地媒体，课堂服务（发现/名册/协议/文件传输）
由 Go 内核 `teacher.exe` 提供，两者通过 `127.0.0.1` 的 HTTP + WebSocket 通信。

```
Go 内核 (teacher.exe)  ──ws://127.0.0.1:8080/ws──▶  Qt 外壳 (tianyan-shell)
  发现/名册/命令/文件                              标题栏/工具栏/八项侧栏/控制中心/白板
```

## 依赖

- Qt **6.5+**（Widgets、WebSockets、Network）
- CMake **3.21+**
- C++17 编译器（MSVC 2022 / Xcode CLT / GCC 11+）

## 构建

### Windows（MSVC 或 MinGW）

```powershell
# 已安装 Qt 时指定前缀即可
cmake -S desktop -B desktop/build -G Ninja -DCMAKE_PREFIX_PATH=C:/Qt/6.8.3/mingw_64
cmake --build desktop/build
# 产物：desktop/build/tianyan-shell.exe
```

没有工具链时，用仓库脚本一键装齐（Qt + CMake + Ninja）：

```powershell
powershell -ExecutionPolicy Bypass -File scripts/build-shell.ps1
```

### macOS

```bash
brew install qt cmake ninja
cmake -S desktop -B desktop/build -G Ninja -DCMAKE_PREFIX_PATH="$(brew --prefix qt)"
cmake --build desktop/build
```

### Linux（含麒麟 / UOS）

```bash
sudo apt install build-essential cmake ninja-build qt6-base-dev qt6-websockets-dev
cmake -S desktop -B desktop/build -G Ninja
cmake --build desktop/build
```

## 运行

外壳由内核自动拉起：把 `tianyan-shell.exe` 放到 `teacher.exe` 同目录，双击 `teacher.exe` 即可。
也可以手动指定：

```bash
./tianyan-shell -url http://127.0.0.1:8080
```

## 与内核的协议

| 方向 | 消息 | 说明 |
|---|---|---|
| 内核 → 外壳 | `{"type":"roster","students":[...]}` | 学生名册（含在线、静音、举手等状态） |
| 内核 → 外壳 | `{"type":"frame","mode":"thumb","id":"…","jpg":"<base64>"}` | 学生缩略图 |
| 内核 → 外壳 | `{"type":"demo",...}` / `{"type":"event","text":"…"}` | 广播状态 / 事件 |
| 外壳 → 内核 | `{"type":"cmd","ids":["…"],"cmd":{...}}` | 命令下发（见下） |
| 外壳 → 内核 | `{"type":"view","id":"…","mode":"full"}` | 全屏查看某学生 |
| 外壳 → 内核 | `POST /api/sendfile` (multipart: `ids`, `file`) | 文件分发 |
| 外壳 → 内核 | `GET /api/info` | 版本通道、数据目录、有线/无线链路 |

支持的命令键：`black`、`lockscreen`、`lock_input`、`mute`、`volume`、`demo`、
`power`、`blocklist`、`block_exempt`、`chat`、`net`。

## 已知边界

- `语音广播` / `网络影院` / `全体遥控` / `远程命令` / `远程设置` 在界面上**置灰并给出原因**，
  不做假实现。音频采集、H.264 编码与键鼠授权通道是下一阶段工作。
- 共享白板目前只在教师端本地绘制，学生端同步需要新增白板消息与渲染层。
- 缩略图仍由内核以 JPEG 提供（现有 Go 采集管线），后续迁到外壳侧做 DXGI + 硬编。
