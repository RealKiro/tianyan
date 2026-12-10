# TianYan HarmonyOS 学生端

这是 HarmonyOS NEXT 原生学生端的工程入口，使用 ArkTS/ArkUI 构建 HAP。
移动端复用教师端 TCP `5555` 的长度前缀 JSON 协议：1 字节类型 `0x01`、4 字节大端长度、UTF-8 JSON。

首阶段功能：教师地址配置、学生身份、在线状态、举手、消息、请求广播、贴边可收起工具栏。
屏幕采集、系统级锁屏和进程管控属于桌面系统能力，需使用 HarmonyOS 的受管设备权限单独实现。

## 构建

```bash
export DEVECO_SDK_HOME=/path/to/Huawei/Sdk    # 或让脚本自动探测
scripts/build-harmony.sh                       # 产物：dist/harmony/tianyan-harmony-unsigned.hap
```

工程默认**不配置签名**（`signingConfigs` 为空，product 不引用签名配置），产出 `-unsigned.hap`。
HarmonyOS NEXT 设备强制校验签名，需在 DevEco Studio 的 Signing Configs 里生成证书后重新打包才能安装。

自动发版（GitHub Actions + 自托管 runner）的开关、注册步骤与排错见
[`docs/HARMONY_CI.md`](../../docs/HARMONY_CI.md)。默认不参与 Release：公共 runner
装不出鸿蒙 SDK，且作业 queued 会卡住整轮发布。
