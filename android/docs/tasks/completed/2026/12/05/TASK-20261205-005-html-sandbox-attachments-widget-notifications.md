# TASK-20261205-005：Android 端富排版 HTML 沙盒阅读器、远端附件按需下载、桌面小组件与系统隐私通知闭环

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **提交哈希**：未提交（按协作规则保持工作区就绪待人工审阅提交）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`PRD.md`](../../../../../product/PRD.md) · [`TESTING.md`](../../../../../development/TESTING.md)

## 1. 背景与目标

对照 `OmniMail-Mobile.fig` 设计规范（画板 `04`、`08.10`、`10`）与 `PRD.md` 待完善能力清单，推进 Android 客户端 `v0.1.0-alpha.6` 最后一公里能力闭环：富文本 HTML 隔离沙盒阅读器、IMAP 远端附件按需流式下载与系统分享另存、`4×2` 真实桌面收件箱小组件、私密空间脱敏状态栏通知（含验证码一键复制）及零敏感信息诊断报告导出。

## 2. 实际交付内容

1. **零脚本富排版 HTML 沙盒阅读器与真实信头信号解析（画板 `04.01` ~ `04.04`）**：
   - 新增 `HtmlMailSandboxSanitizer`：剥离 `<script>/<iframe>/<object>/<form>/on*=/javascript:`，支持 `multipart/related` 内联 `cid:` 图片转受控体积 `data:image/*;base64` URI，默认将远程 `http(s)://` 图片与 CSS `url(...)` 改写为 `data-omnimail-src` 并精确统计拦截数，注入严格 CSP 与 44 项浅/深双模排印样式；
   - 新增 `MailHeaderSignalParser` 并升级 `ImapCachedMessage`：自动校验 `Authentication-Results`（SPF/DKIM/DMARC）与发件显示名域名仿冒风险，自动提取 `text/calendar` `.ics` 日程邀请成卡及增量收信动态验证码，同时补齐 Gmail OAuth2 IMAP `XOAUTH2` 握手支持；
   - 新增 `MailHtmlSandboxWebView` 并接入 `MailDetailScreen`：禁用 JS、文件与存储访问，未授权时开启 `blockNetworkLoads` 物理断网，支持「富排版 / 纯文本」切换、单封放行远程图片（钓鱼邮件强制锁死外链跳转）及 Chrome Custom Tabs 安全外跳。
2. **IMAP 远端附件按需下载、本地加密落盘与 `FileProvider` / SAF 预览另存（画板 `04.03` & `06.04`）**：
   - 扩展 `MailAttachment.remoteFetchLocator`、`ImapInboxClient.fetchAttachment`（校验 `UIDVALIDITY` 与 15 MB 上限）与 `InboundAttachmentService`，将按需拉取的附件经 `EncryptedFileAttachmentStore` AES-256-GCM 密封缓存并同步更新 Room 附件表；
   - 重构 `AttachmentSafePreviewSheet` 与 `AttachmentExportHelper`（受控 `cache-path` `FileProvider`，自动清理 15 分钟前残留临时文件）：支持按需拉取进度、位图安全采样缩略预览、UTF-8 文本只读预览、调用系统应用打开/分享及 SAF `CreateDocument` 另存到手机目录。
3. **`4×2` 桌面主屏小组件、系统隐私分级通知与脱敏诊断导出（画板 `08.10` & `10.01` ~ `10.02`）**：
   - 新增 `OmniMailInboxWidgetProvider`（适配浅/深双模 `RemoteViews`），展示空间未读计数、最新 2 封邮件直达与快捷写信胶囊；私密空间或开启锁屏脱敏时自动遮蔽发件人与标题，并在「设置 → 存储与小组件」支持一键请求固定至主屏幕；
   - 新增 `OmniMailNotificationNotifier`、`OtpCopyBroadcastReceiver` 与 `OmniMailApplication` 同步入库监听：支持 Android 13+ `POST_NOTIFICATIONS` 动态申请、私密空间锁屏脱敏、点击直达对应邮件详情及通知栏一键复制动态验证码并自动标为已读；
   - 实现 `SettingsDataRepository.buildSanitizedDiagnosticReport`，输出零敏感信息（0 邮箱地址 / 0 令牌 / 0 邮件内容）运行健康快照并支持复制与系统分享导出，版本号升至 `0.1.0-alpha.6`（`versionCode = 6`）。

## 3. 验证结果与未验证边界

- **源码行数与编码红线**：扫描 `android/` 下全部 `156` 个手写 `.kt`、`.kts`、`.xml` 文件，**0 个文件超过 200 行**，**0 个 UTF-8 BOM 文件**。
- **自动化单测、Lint 与双包构建**：执行 `.\gradlew.bat :core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:lintDebug :app:assembleDebug :app:assembleRelease --no-daemon` 全量零错误通过：
  - `:core:data:testDebugUnitTest` **41 项**单测 + `:app:testDebugUnitTest` **8 项**单测（共 **49 项**自动化单元测试，0 失败 / 0 错误）；
  - `:app:lintDebug` **0 Error** 通过；
  - 产物：`app-debug.apk`（`31.77 MB`）、已签名 R8 瘦身包 `app-release.apk`（`4.63 MB`）。
- **未覆盖边界**：本次按协作规则未自动拉起模拟器或执行 `git commit`；桌面启动器对 `requestPinAppWidget` 弹窗样式因各厂商 Launcher 实现略有差异（不支持自动弹窗的桌面可通过长按主屏手动添加）。
