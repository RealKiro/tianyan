## CI 测试签名

为了让后续 APK 覆盖更新，Release 使用固定测试 keystore。只需生成一次并将其 Base64 内容保存为 GitHub Repository Secret `ANDROID_TEST_KEYSTORE_B64`：

```bash
keytool -genkeypair -v -keystore ci-release.keystore \
  -storepass android -keypass android -alias tianyan-test \
  -keyalg RSA -keysize 2048 -validity 10000 \
  -dname "CN=TianYan CI, OU=Test, O=TianYan, L=CI, ST=CI, C=CN"
base64 -w 0 ci-release.keystore
```

Windows PowerShell：

```powershell
[Convert]::ToBase64String([IO.File]::ReadAllBytes('ci-release.keystore'))
```

不要把 keystore 提交到仓库。Actions 使用同一签名并递增 `versionCode`，后续 APK 可以覆盖安装。
