# Android 端构建与启动

## 环境要求

- **JDK**：推荐本机 `JDK 21`（例如 `D:\Java21`，编译字节码目标统一锁定为 `JVM 17`）。
- **Android SDK**：`E:\Android\Sdk`（需包含 `platforms;android-35` 与 `build-tools;35.0.0+`；首次本地运行由 `android/local.properties` 指定且不纳入 Git 版本库）。
- **Gradle Wrapper**：仓库内置 `android/gradlew` / `android/gradlew.bat`（`Gradle 8.14.5`）。

## 常用构建与检查命令

在 PowerShell 中进入 `android/` 目录执行：

```powershell
$env:JAVA_HOME = "D:\Java21"
$env:PATH = "$env:JAVA_HOME\bin;$env:PATH"
Set-Location android

# 1. 运行全模块单元测试（契约、数据层与宿主 ViewModel）
.\gradlew.bat :core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest --no-daemon

# 2. 构建 Debug 开发安装包（输出至 android/app/build/outputs/apk/debug/app-debug.apk，约 30.4 MB）
.\gradlew.bat :app:assembleDebug --no-daemon

# 3. 构建可直接真机安装的已签名 R8 压缩瘦身包（输出至 android/app/build/outputs/apk/release/app-release.apk，约 4.2 MB）
.\gradlew.bat :app:assembleRelease --no-daemon

# 4. 执行 Android Lint 静态检查
.\gradlew.bat :app:lintDebug --no-daemon
```
