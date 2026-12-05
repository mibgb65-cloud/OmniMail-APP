# TASK-20261205-004：Android 端 120Hz/LTPO 高帧率引擎与真实后端可用化闭环

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **提交哈希**：未提交（按协作规则保持工作区就绪待人工审阅提交）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`TECH_STACK.md`](../../../../../architecture/TECH_STACK.md) · [`BUILD.md`](../../../../../development/BUILD.md)

## 1. 背景与可用化缺口分析

为将 Android 客户端推进至用户可绑定真实邮箱日常收发使用、且在现代旗舰机上享受满血高刷与省电兼顾的阶段，全面盘点并解决两类核心缺口：
1. **高刷新率与 LTPO 自适应缺口**：
   - 此前未向系统窗口声明同分辨率峰值 `preferredDisplayModeId`，在 HyperOS / ColorOS / OriginOS 等国产 ROM 默认策略下易被锁 60Hz；
   - 未结合列表滑动、页面转场与静止阅读态向系统传递 LTPO 帧率提示。
2. **真实后端链路断点**：
   - 首次接入向导默认未区分沙盒示例与真实表单，且绑定后未自动触发首次拉信，缺少一键清空内置演示种子数据入口；
   - IMAP 解析器未支持纯 HTML 邮件正文脱敏提取、非标准日期容错与可读时间格式化；
   - SMTP 发信不支持真实附件 `multipart/mixed` 封装、Gmail 465→587 自动回退、OAuth2 PKCE + Gmail REST / Microsoft Graph HTTPS 发信回退与已发送本地归档，且写信页未接入系统文件选择器；
   - BYOK AI 设置槽位需完整支持 Base URL / Model / API Key 三元配置，且需接入 `WorkManager` 系统级后台周期增量同步调度。

## 2. 完成内容

1. **高帧率与 LTPO 自适应帧率引擎（`DisplayFrameRateController.kt` + `RefreshRatePolicy`）**：
   - 实现 `Modifier.omniAdaptiveFrameRate` 与纯函数档位协商器 `selectTargetDisplayMode`：支持 `ADAPTIVE_LTPO`（同物理分辨率选最高刷新率 `Display.Mode` 解锁 90/120/144Hz 上限；触摸/转场活跃期提升帧率，静止 1.6s 后自动降回低功耗提示交由 LTPO 面板降频省电）、`HIGH_MAX`（常驻峰值高刷）与 `STANDARD_60`（60Hz 省电锁定）；
   - 在「设置 → 通用与外观」落地三档实时切换卡片与当前硬件刷新率档位状态展示。
2. **真实协议收发、Chrome Custom Tabs OAuth2 PKCE 与加密附件闭环（`:core:data` & `:app`）**：
   - **IMAP 增强**：`ImapInboxClient` 放宽抓取上限并提升容错；`HtmlMailPlainConverter` + `ImapCachedMessage` 支持纯 HTML 邮件正文剥离 `<style>/<script>`、实体解码与段落换行保留，补齐多格式 RFC 日期兜底与友好时间标签；
   - **SMTP 多附件封装与双通道回退**：`MimeMessageComposer` 生成合规 `multipart/mixed`（UTF-8 Base64 编码与 SMTP 透明点填充）；`openSmtpWithFallback` 支持 Gmail 465 握手超时自动回退 587 STARTTLS；`OAuthPkceAndHttpsClient` 实现 OAuth2 PKCE S256 授权会话（兼容 `id_token` 提取与 `loginHint` 安全回退）、令牌自动刷新及 Gmail REST / Microsoft Graph HTTPS 发信回退；真实投递成功后自动归档至当前空间 `SENT` 已发送文件夹；
   - **Custom Tabs 授权唤起与回调边界校验**：引入 `androidx.browser:browser:1.8.0` 通过 Chrome Custom Tabs 唤起系统级隔离授权，统一 `AndroidManifest.xml` 单斜杠/双斜杠 `app.omnimail.android` 回调过滤器并在 `MainActivity.parseOAuthRedirectIntent` 做严格 `host`/`path` 边界校验；
   - **本地加密附件仓与文件选择器**：`ComposeAttachmentUriReader` 在 IO 线程流式读取系统 `OpenMultipleDocuments` URI（强制 15 MB 上限），经 `EncryptedFileAttachmentStore` 以 AES-256-GCM 信封加密落盘至 `noBackupFilesDir/attachments/<spaceId>/`；
   - **真实账户激活、样板清理与 BYOK 对齐**：`connectAccount` 与 `completeOAuthSession`（含异常时 Keystore 凭据回滚保护）成功后自动触发首次增量同步；支持一键清空内置演示账号与样板邮件；对齐 `ai.baseUrl` / `ai.model` / `ai.apiKey` 三元配置。
3. **系统后台周期增量同步（`OmniMailSyncWorker.kt`）**：
   - 引入 `androidx.work:work-runtime-ktx:2.10.0`，按用户设置（15/30/60 分钟或仅手动）动态注册联网与非低电量约束的唯一周期同步任务，并将应用版本号升级至 `0.1.0-alpha.5`（`versionCode = 5`）。

## 3. 验证结果

- **源码行数红线**：扫描 `android/` 下全部 135 个手写 `.kt`、`.kts`、`.xml` 文件，最高 193 行，**0 个文件超过 200 行**。
- **全模块单测、Lint 与双包构建**：执行 `.\gradlew.bat :core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:lintDebug :app:assembleDebug :app:assembleRelease --no-daemon` 全量零错误通过：
  - `:core:data:testDebugUnitTest` **38 项**单测 + `:app:testDebugUnitTest` **7 项**单测（共 **45 项**自动化单元测试，0 失败 / 0 错误）；
  - `:app:lintDebug` **0 Error** 通过；
  - 构建产物：`app-debug.apk`（`31.71 MB`）、已签名 R8 压缩包 `app-release.apk`（`4.53 MB`）。
