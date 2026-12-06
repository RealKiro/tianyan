# TianYan iOS 学生端

该目录提供 iPad/iPhone 原生 SwiftUI 学生端的基础实现。真机安装需要 macOS、Xcode、Apple Developer 签名和教师端 TCP `5555` 的网络权限。

当前实现包含教师地址、学生名称、连接状态、举手、消息和广播请求；屏幕采集与系统级锁定需要分别申请 ReplayKit/受管设备能力，不能从 Windows API 直接移植。
