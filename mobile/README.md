# TianYan 原生移动客户端

- `android/`：Android 原生学生端，连接教师端 TCP `5555`。
- `harmony/`：HarmonyOS NEXT ArkTS/ArkUI 工程入口。

移动端不能直接复用 Windows 的 Win32 工具栏、屏幕采集和系统锁定实现；协议层复用 `internal/protocol` 的长度前缀 JSON 格式。原生 APK/HAP 的 CI 发布需分别配置 Android SDK/Gradle 和 HarmonyOS DevEco/签名凭据后再加入 Release 工作流。
