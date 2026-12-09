# Android 端架构概览

`android/` 独立承载 OmniMail Android 客户端工程源码与 `docs/` 文档系统，与 [`desktop/`](../../../desktop/docs/architecture/OVERVIEW.md)、[`ios/`](../../../ios/docs/architecture/OVERVIEW.md) 在仓库根目录下按端物理隔离（架构选型见 [`ADR-001`](../decisions/ADR-001-android-tech-stack-and-architecture.md)，视觉令牌与全画板规范见 [`DESIGN_SPEC.md`](DESIGN_SPEC.md)）。

## 模块分层与依赖方向

```mermaid
flowchart TD
    APP[":app (Activity 宿主 / 响应式路由 / 画板 01-14 页面 / ViewModel / Mock 层)"]
    DS[":core:designsystem (44 项 DTCG 令牌 / Light & Dark 主题 / 公共组件)"]
    DATA[":core:data (按空间隔离加密 Room + FTS4 / Keystore 凭据盒 / 协议与隐私守卫)"]
    CONTRACT[":core:contract (纯 Kotlin 领域实体 / 7 大 Repository 接口 / 种子集)"]

    APP --> DS
    APP --> DATA
    APP --> CONTRACT
    DS --> CONTRACT
    DATA --> CONTRACT
```

- **`:core:contract`**（`app.omnimail.core.contract`）：前后端唯一共享契约层，包含账户/空间、邮件/安全/附件、写信/Outbox/对话/联系人、日历/规则/AI 领域模型及 `OmniMailRepositoryBundle` 聚合的 7 个业务 Repository 接口。
- **`:core:designsystem`**（`app.omnimail.core.designsystem`）：封装 44 项双模语义颜色令牌（含深色模式低亮度头像自动提亮）、间距/圆角阶梯、排印规范与 `OmniMotion` 全局空间转场/微交互动效令牌，以及 `OmniLogoTile`、`WorkspaceHeader`、`ElevatedSheetSurface`、`FloatingBottomDock`、`DualPaneNavigationRail`、`MailRowItem` 等复用组件。
- **`:core:data`**（`app.omnimail.core.data`）：
  - **多空间加密存储与私有全文索引（`db/`）**：目录库与各工作空间库按 `spaceId` 独立打开 Room SQLite 实例；记录载荷经 AES-256-GCM 行级加密落盘，全文索引 `PrivateSearchIndex` 仅写入基于 Android Keystore HMAC-SHA256 派生的十六进制单/双字词元，不在索引表保存明文。
  - **硬件背书凭据盒与输入边界（`security/`）**：`AndroidKeystoreCredentialVault` 优先请求 StrongBox 硬件密钥存储授权码、Token 与 BYOK 密钥（调试模拟器支持软件 Keystore AES-256-GCM 安全降级，发布包强制硬件背书）；`InputBoundaryValidator` 统一校验邮箱、端口、公网主机解析结果并禁用外部 HTTP 重定向。
  - **协议诊断、多通道收发、附件仓与后台同步（`protocol/`、`network/`、`privacy/`、`service/`）**：实现 10+ 邮箱服务商预设、Gmail 应用密码去空格、网易 RFC2971 ID 握手、4 步连接探测（支持保留演示域名本地沙盒核验）、IMAP（含 `HtmlMailSandboxSanitizer` 零脚本沙盒净化、内联 `cid:` Data URI、SPF/DKIM/DMARC 信头与 `.ics` 日程邀请解析及远端附件按需流式下载）/JMAP 收件、SMTP（含 `multipart/mixed` 附件编码与 Gmail 465→587 回退）/JMAP 发信、OAuth2 PKCE S256 授权与 Gmail REST / Microsoft Graph HTTPS 发信回退、`EncryptedFileAttachmentStore` + `InboundAttachmentService` 本地出入站加密附件仓、`OmniMailSyncWorker`（`WorkManager` 周期增量同步）、持久化 `OutboxDispatcher`（不确定投递结果不自动重投并归档已发送）、5 步 `PrivacyGuard`、中英文历史引用剥离与联系人 `+alias` 聚合。
- **`:app`**（`app.omnimail.android`）：`OmniMailApplication` 与 `MainActivity` 启用 Edge-to-Edge、`ACTION_SEND` / `mailto:` / `oauth2redirect` / 通知与小组件直达解析，内置 `DisplayFrameRateController`（90/120/144Hz 峰值解锁与 LTPO 自适应降频）、`MailHtmlSandboxWebView` 隔离沙盒富排版阅读器、受控 `FileProvider` 附件预览分享、`OmniMailInboxWidgetProvider`（`4×2` 桌面小组件宿主）与 `OmniMailNotificationNotifier`（私密空间脱敏状态栏通知与验证码一键复制广播），按 `<600dp` 单栏与 `>=600dp` 双栏自适应承载画板 `01` ~ `14` 全量业务流。
