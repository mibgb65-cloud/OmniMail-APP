# TASK-20261205-012：终局 R8 签名打包验收、全仓规范核查与冷启动核心流冒烟

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 目标与自主设计决策

1. **版本定版与全模块构建门禁**：
   - 将 [`build.gradle.kts`](../../../../../../app/build.gradle.kts) 升级至 `versionCode = 9`、`versionName = "0.1.0-alpha.9"`；
   - 在 `JAVA_HOME="D:\Java21"` 下完整执行 `task android:verify`（`:core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest`、`:app:lintDebug`、`:app:assembleDebug`）与 `task android:release`（已签名 R8 混淆瘦身 `:app:assembleRelease`）。
2. **Release 包非硬件 Keystore 环境稳健性加固**：
   - 在 [`MailChannels.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/repository/MailChannels.kt)、[`ProxyRouteResolver.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/network/ProxyRouteResolver.kt) 与 [`ForegroundImapIdleManager.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/service/ForegroundImapIdleManager.kt) 中对 `CredentialVault` 读取补充 `GeneralSecurityException` 防护：在无硬件 TEE 的软件模拟设备上运行 Release 包时，专用代理读取异常严格走 `ProxyUnreachableException`（Fail-Closed 绝不降级直连），前台 IDLE 与后台拉信静默降级不闪退，同时已落盘的本地加密邮件保持离线可读。
3. **全仓工程红线终审与冷启动核心流冒烟**：
   - 扫描全部 178 个手写源码/构建文件（`0` 个超 200 行、`0` 个 UTF-8 BOM）、27 个 Markdown 文档相对链接（`0` 个断链）及全仓零测试凭据或私人邮件泄漏；
   - 在 `emulator-5554` 实测 `app-release.apk`（`4.79 MB`）签名核验与 `1,388 ms` 冷启动，随后回装 `app-debug.apk`（`32.79 MB`）走通收件箱、阅读器、文件夹中枢与设置页（`v0.1.0-alpha.9`），`adb logcat -b crash` 零崩溃。

## 2. 产物指标汇总

- **自动化单元测试**：`60 / 60` 全绿通过（`:core:data:testDebugUnitTest` 52 项 + `:app:testDebugUnitTest` 8 项）；
- **静态检查**：`:app:lintDebug` 与 `:app:lintVitalRelease` 零错误通过；
- **最终安装包体积**：
  - 已签名 R8 混淆瘦身包 `app-release.apk`：**`4.79 MB`**（`5,022,027` 字节）；
  - 联调开发包 `app-debug.apk`：**`32.79 MB`**（`34,383,044` 字节）。
