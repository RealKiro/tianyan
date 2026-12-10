# 天眼电子教室 __VERSION__ · __CHANNEL_LABEL__

> 发布时间：__DATE__　|　构建通道：`__CHANNEL__`　|　提交：__COMMIT__

__CHANNEL_NOTICE__

---

## 一、本次修复

__FIXES__

## 二、本次优化

__IMPROVEMENTS__

## 三、已知问题

__KNOWN_ISSUES__

## 四、我该下载哪个包？

### Windows（教室主机 / 学生机）

| 文件 | 适用场景 |
|---|---|
| `tianyan-setup.exe` | **推荐**。标准安装，创建开始菜单与桌面快捷方式，含教师端与学生端 |
| `tianyan-portable-windows-amd64.zip` | 便携验证。解压即用，不写注册表，适合临时机器或快速试跑 |
| `tianyan-teacher-*.exe` / `tianyan-student-*.exe` | 单端安装。只部署教师机或只部署学生机时使用 |

- 系统要求：Windows 10 1809+ / Windows 11，64 位。
- 教师端需要 `tianyan-shell.exe`（Qt 外壳）才能获得完整界面；安装包已自带，便携包若缺少该文件会自动回退到内置原生窗口。

### macOS

| 文件 | 适用场景 |
|---|---|
| `tianyan-macos-arm64.dmg` | Apple Silicon（M1/M2/M3/M4） |
| `tianyan-macos-amd64.dmg` | Intel 机型 |

- 首次打开：右键 → 打开，或执行 `xattr -cr /Applications/TianYan-Teacher.app`（未签名）。

### Linux / 国产化平台

| 文件 | 适用场景 |
|---|---|
| `tianyan-*-amd64.deb` | Debian / Ubuntu / 统信 UOS（x86_64） |
| `tianyan-*-arm64.deb` | 麒麟 / UOS（飞腾、鲲鹏等 ARM64） |
| `tianyan-*-loong64.deb` | 龙芯 3A5000/3A6000（LoongArch） |
| `tianyan-*-mips64el.deb` | 早期兆芯 / 龙芯 MIPS 平台 |

> 国产平台的教师端图形界面依赖 Qt 6 运行库；若目标机器缺少，请优先安装 `*-installers.zip` 中的教师端与 Qt 依赖包。

### Android / iOS（教师端 + 学生端，统一不签名）

| 文件 | 内容 |
|---|---|
| `tianyan-android-unsigned.zip` | `tianyan-student.apk`（学生端）、`tianyan-teacher.apk`（教师端）、`README-unsigned.txt` |
| `tianyan-ios-unsigned.zip` | `tianyan-student.app`、`tianyan-teacher.app`，未签名 |

- 两个角色共用同一份代码，靠 `-role` 切换；教师端在手机上监听 `:5555`，学生端填教师机局域网 IP 即可连。
- **本仓库统一发布不签名版本**：Android 未签名包在部分系统上会被拒绝安装，需自行用 `apksigner` 以自有密钥签名；iOS 需自签或用 Xcode 重签后才能真机安装。
- 移动端与桌面端协议一致，可以「手机教师 + 桌面学生」或「桌面教师 + 手机学生」混合组课。

### 通道选择

> **本项目的通道语义与业界惯例相反：预览版（Alpha）比测试版（Beta）缺陷更少。**
> 字母顺序不代表成熟度，请不要看到 alpha 就以为是更粗糙的早期版本。

| 通道 | 含义 | 建议 |
|---|---|---|
| `Alpha 预览版` | **缺陷最少**：主流程已内部回归，接近可发布状态 | 想提前用新功能又要求稳定，选它 |
| `Beta 测试版` | 缺陷多于预览版：功能齐全但改动激进、仍在打磨 | **默认下载**，适合愿意尝鲜并反馈问题的人 |
| `正式版` | 通过实机验证 | 教学生产环境使用 |

成熟度排序：**预览版（Alpha）> 测试版（Beta）**。

---

## 五、安装与升级

1. 教师机：安装后双击「天眼教师端」，出现原生窗口即成功；失败请看同目录 `teacher.log`。
2. 学生机（Windows，管理员）：
   ```
   student.exe -set-password -pass 你的密码
   student.exe -install -daemon -name 01号机 -teacher 教师IP -key 共享密钥
   ```
3. 升级：直接覆盖安装，名册与策略保留；跨大版本建议先导出名册（`/api/export`）。

## 六、校验

下载页附件含 `SHA256SUMS.txt`：

```bash
sha256sum -c SHA256SUMS.txt      # Linux / macOS
certutil -hashfile <文件> SHA256  # Windows
```

## 七、本次提交

```
__COMMITS__
```

## 八、反馈

请附上：操作系统与版本、教师端/学生端通道、`teacher.log` 或学生端日志、
复现步骤。反馈越具体，修复越快。
