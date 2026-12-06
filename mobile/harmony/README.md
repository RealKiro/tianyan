# TianYan HarmonyOS 学生端

这是 HarmonyOS NEXT 原生学生端的工程入口，使用 ArkTS/ArkUI 构建 HAP。
移动端复用教师端 TCP `5555` 的长度前缀 JSON 协议：1 字节类型 `0x01`、4 字节大端长度、UTF-8 JSON。

首阶段功能：教师地址配置、学生身份、在线状态、举手、消息、请求广播、贴边可收起工具栏。
屏幕采集、系统级锁屏和进程管控属于桌面系统能力，需使用 HarmonyOS 的受管设备权限单独实现。
