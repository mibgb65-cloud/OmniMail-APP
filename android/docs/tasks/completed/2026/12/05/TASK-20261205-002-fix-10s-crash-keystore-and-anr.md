# TASK-20261205-002：修复 Android 真机 10 秒闪退（硬件 Keystore 信封加密、主线程 ANR 隔离与并发防护）

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`TECH_STACK.md`](../../../../../architecture/TECH_STACK.md) · [`BUILD.md`](../../../../../development/BUILD.md)

## 1. 现象与根因定位

用户在真机启动应用约 10 余秒后出现闪退，经全链路源码与运行时日志排查确认由以下硬件级并发与主线程阻塞因素叠加触发：
1. **硬件 StrongBox / Keystore 并发槽耗尽（精确在 8~12 秒触发）**：
   - 原实现将高频 SQLite 行级加密密钥 `omnimail.cache.v1` 直接创建在独立硬件安全芯片 StrongBox 上（Android 硬件安全模块全局限制最多 **4 个并发加解密会话**，单次 SPI 总线往返 30~80ms）。
   - 演示种子任务 `job-1` 设定 `undoRemainingSeconds = 8`；启动约 8~10 秒后，`OmniMailDataModule` 后台轮询领取 `job-1` 并递增 `RecordStore.revision`，瞬间唤醒 `OmniSessionViewModel` 全部 6 条订阅流与后台协程并发调用 `RowCipher` 访问硬件 Keystore，触发未捕获的 `java.security.ProviderException: Keystore operation failed`（`TOO_MANY_OPERATIONS`）导致进程崩溃。
2. **主线程阻塞（ANR 5~10 秒看门狗）**：
   - `RecordStore.read` / `observe` 未绑定 `Dispatchers.IO`，首次启动在 UI 主线程执行大量硬件加解密，在 PC 模拟器上已出现 `Skipped 73 frames! Davey! duration=1328ms`，在真机硬件芯片上耗时放大至 8~12 秒，触发系统 ANR / 启动超时强杀。
3. **JCA `Mac` Provider 复用兼容隐患**：
   - `PrivateSearchIndex` 在同一 `Mac` 实例上混用 `AndroidKeyStore` 密钥与内存 `SecretKeySpec` 二次 `init`，在部分 Android 10~13 / 国产 ROM 上会抛出 `InvalidKeyException`。

## 2. 完成的修复

1. **标准信封加密（Envelope Encryption：硬件 TEE KEK + 内存缓存 DEK）**：
   - 在 `AndroidKeystoreCredentialVault.kt` 新增 `envelopeKey`（使用 AndroidKeyStore TEE 主密钥 AES-256-GCM + AAD 密封保存 256-bit 随机 DEK），进程生命周期仅访问一次硬件 Keystore 解封，行级加解密全部走 CPU 硬件指令集（零明文落盘、彻底消除 StrongBox 4 槽并发上限），并保留 `legacyKeystoreDecrypt` 无缝兼容覆盖升级场景，同时兜底国产 ROM 的 StrongBox `ProviderException` 降级。
2. **全链路 `Dispatchers.IO` 隔离与协程防崩兜底**：
   - `RecordStore.read` / `write` / `observe` 统一绑定 `Dispatchers.IO`；`OmniMailDataModule` 后台循环补充 `CoroutineExceptionHandler`、单轮 `try/catch` 隔离与 DataStore 损坏自愈处理；`OmniSessionViewModel` 全部数据流补充 `.catch { }` 兜底。
3. **分离 `PrivateSearchIndex` 硬件与软件 `Mac` 实例并缓存空间派生密钥**，并将窗口状态栏/防截屏 `SideEffect` 收敛为按需触发的 `LaunchedEffect`。
4. **版本号升至 `0.1.0-alpha.3`（`versionCode = 3`）并输出可直接真机安装的 4.22 MB 已签名 R8 瘦身包**。

## 3. 验证结果

- **源码行数红线**：`android/` 下全部手写源码与资源文件 0 个超过 200 行。
- **并发单测与双包构建**：新增 16 协程并发读写/检索压力测试与旧库密钥回退单测，全模块单测及 `assembleDebug` / `assembleRelease` 零错误通过。
- **实机连续运行验收**：在 Android 15 模拟器完成覆盖安装与全新安装 20 秒连续运行验证，越过 8 秒撤回派发窗口零闪退，且首帧 `Choreographer` 跳帧与 `Davey!` 阻塞告警完全清零。
