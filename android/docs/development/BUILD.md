# Android 端构建与启动

## 环境要求

- **JDK**：推荐本机 `JDK 21`（例如 `D:\Java21`，编译字节码目标统一锁定为 `JVM 17`）。
- **Android SDK**：`E:\Android\Sdk`（需包含 `platforms;android-35` 与 `build-tools;35.0.0+`；首次本地运行由 `android/local.properties` 指定且不纳入 Git 版本库）。
- **Gradle Wrapper**：仓库内置 `android/gradlew` / `android/gradlew.bat`（`Gradle 8.14.5`）。

## 常用构建与检查命令

### 1. 仓库根目录 `task` 快捷门禁（推荐）

在仓库根目录直接执行（与桌面端 `task build` / `task verify` 互不干扰）：

```powershell
# 运行 Android 全模块单元测试
task android:test

# 执行 Android Lint 静态检查
task android:lint

# 构建 Android Debug 开发版安装包（app-debug.apk）
task android:build

# 构建已签名 R8 压缩瘦身包（app-release.apk）
task android:release

# 一键串联执行单测 + Lint + Debug 构建门禁
task android:verify
```

### 2. 直接调用 Gradle Wrapper

在 PowerShell 中进入 `android/` 目录执行：

```powershell
$env:JAVA_HOME = "D:\Java21"
$env:PATH = "$env:JAVA_HOME\bin;$env:PATH"
Set-Location android

# 1. 运行全模块单元测试（契约、数据层与宿主 ViewModel）
.\gradlew.bat :core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest --no-daemon

# 2. 构建 Debug 开发安装包（输出至 android/app/build/outputs/apk/debug/app-debug.apk，约 31.7 MB）
.\gradlew.bat :app:assembleDebug --no-daemon

# 3. 构建可直接真机安装的已签名 R8 压缩瘦身包（输出至 android/app/build/outputs/apk/release/app-release.apk，约 4.5 MB）
.\gradlew.bat :app:assembleRelease --no-daemon

# 4. 执行 Android Lint 静态检查
.\gradlew.bat :app:lintDebug --no-daemon
```
