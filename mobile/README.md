# TianYan 原生移动客户端

Android/iOS 移动客户端统一使用 Go + Gio 编写界面和通信代码，不使用 WebView 或浏览器壳；教师端/学生端通过构建参数切换。HarmonyOS 使用 ArkUI 外壳，协议和业务语义保持一致。

所有端统一使用教师控制 TCP `5555` 的长度前缀 JSON 协议，因此 PC 教师端可以直接连接 Android、HarmonyOS、iOS 学生端；移动教师端也可以监听同一协议管理 PC 学生端。

| 平台 | 学生端 | 教师端 | 侧载产物 |
| --- | --- | --- | --- |
| Windows/Linux/macOS | 已有桌面客户端 | 已有教师服务和控制台 | 安装包 |
| Android 平板 | `android/` 原生入口 | 复用同一协议实现移动教师控制台 | APK |
| HarmonyOS 平板 | `harmony/` ArkTS/ArkUI 入口 | 复用同一协议实现移动教师控制台 | HAP/App Pack |
| iPad/iPhone | `ios/` SwiftUI 原生入口 | 复用同一协议实现移动教师控制台 | IPA/侧载 |

移动端不依赖浏览器访问本地端口。侧载不需要上架应用商店，但 Android 需要 APK 签名，iOS 需要 Apple 开发者签名，HarmonyOS 需要 HAP/App Pack 签名。屏幕采集、系统级锁屏等能力按各平台权限分别实现，协议和课堂控制语义保持一致。
