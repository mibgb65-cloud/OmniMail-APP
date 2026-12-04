# 架构概览

### 账户网络与代理

- SQLite v18 `account_proxies` 保存账户级 `custom`（专用代理）与 `off`（强制直连）覆盖项，代理密码独立加密存储于当前空间 `secrets.vault`（`account:<id>:proxy_pass`），无记录即继承工作空间，随账户删除级联清理。路由注册表采用无锁库外 I/O 与代际计数，修改账户策略时仅撤销并重连该账户（含全量历史同步与待发队列唤醒）；修改空间全局代理时仅重连继承策略的账户。
- 邮件协议、后台全量与联系人历史回填、附件下载、OAuth 令牌刷新及 Gmail/Graph/JMAP 发件共用按账户的 TCP/HTTP 选路；专用模式严格阻断回退、忽略系统绕过列表且禁用本机 MX/SRV 邮箱域名发现。放行邮件外链图片时，`RestoreRemoteImagesProxied` 将 `<img data-omnimail-src>`、`data-omnimail-bg` 与 CSS `omnimail-css-url` 统一改写至 `/omnimail-remote-image/`，由后端校验邮件归属与公网目标（禁内网/回环 SSRF、禁 SVG、剥离敏感头）并经所属账户代理（明文 `http://` 走标准 HTTP 代理转发）流式返回。OAuth 本机回调、外部浏览器自身登录页、Muse Mail、WorkBuddy 与应用级 AI/更新器不属于账户邮件协议连接。
- OAuth 唤起外部浏览器前对专用代理执行握手与鉴权预检（未就绪立即阻断打开浏览器）；`FlowOptions` 分离普通 `login_hint` 与 Outlook 主邮箱兼容模式以保留 OIDC 身份声明，Outlook 备用 SMTP 节点探测复用同一代理上下文。
- 代理不可达或路由切换撤销连接且确认零字节送出时，`outbox_jobs` 保持退避重试且不消耗重试预算；已提交但未收到最终确认的邮件不自动重发。

### 未读状态与通知

- SQLite v6 为未读作用域和 IMAP 待写回队列建立索引。全部已读在同一事务内选取实际未读 ID、更新邮件、重算会话并入队；撤销只针对返回的 ID。未确认的小批操作在事务内复核 50 封阈值，避免并发收信绕过确认。
- IMAP 每轮按序取最多 500 项，每个远端邮箱只选择一次，同类操作每 200 个 UID 压成区间；同一 UID 的相依操作保持顺序。同步检查最近 120 封及最多 240 封历史未读邮件，且不会用服务器旧标志覆盖本地待发送的操作；`IDLE` 实时唤醒在已初始化收件箱后仅快速同步 `INBOX`，所有控制/标志命令均受命令级超时保护并在超时后主动断开半开连接。
- 多账号后台同步由全局 4 槽并发信号量与单批 20 MiB 报文体积上限约束；CAS 层复用包级并发安全 `zstd` 编解码器，SQLite 连接限制页缓存上限，列表分页采用 `1 + 2` 批量查询（不传正文与原始头），发件调度器按最近到期定时与入队信号按需唤醒。
- 入库提交后，只有增量新增的收件箱邮件可进入自动回复；通知还要求最终未读、规则未静默且系统通知设置已开启。Windows 在 1.8 秒窗口内聚合，不传正文。标为已读时按范围清理待弹队列，切换空间则全部清理。

仓库根目录统一管理跨端入口与 CI 工作流，各端（`desktop/`、`android/`、`ios/`）独立维护各自的源码与 `docs/` 文档系统。`desktop/` 是纯 Go 零 CGO 桌面后端模块，`desktop/frontend/` 是 React 19 + TypeScript 5.9 前端模块，支持 Windows 10/11 (x64)、macOS 12+ Universal 与主流 Linux 桌面 (`amd64` / `arm64`)。

```text
React 19 工作台 (src/services/backendClient.ts)
  → Wails v3 TypeScript 强类型绑定 & 16 类异步事件总线 (omnimail:*)
  → desktop/main.go 注册的 12 个 Go Services + 受控本地媒体流 (/omnimail-cid/, /omnimail-attachment/)
  → internal/{profilemgr, accounts, oauth, mailproto, syncer, search, outbox, contacts, rules, ai, security, diagnostics, storage, musemail, workbuddymail, mcpserver, updater}
  → %APPDATA%\OmniMail\bootstrap.json → getDataDir()\profiles\<profileId>\{mail.db, secrets.vault, settings.json, blobs/}
```

- **12 个可信边界 Wails v3 Service**：`DesktopService`、`ProfileService`、`AccountService`、`MailService`、`ComposeService`、`ContactService`、`RuleService`、`AiService`、`DiagnosticService`、`MuseMailService`、`WorkBuddyMailService`、`McpService`；所有外部输入、网络协议交互、文件读写与凭据加解密均收敛在 Go 侧完成。
- **无云登录本地多空间与存储隔离**：每个本地空间拥有独立 `mail.db`（`modernc.org/sqlite` WAL + 外键 + FTS5 `trigram`）、独立 DPAPI 加密 `secrets.vault` 与独立 CAS 目录（`blobs/raw/*.eml.zst`、`blobs/attachments/`）；目录迁移或 ZIP 备份前自动暂停后台 `SyncWorker` 并执行 `PRAGMA wal_checkpoint(TRUNCATE)`。
- **双连接同步管线与安全闭环**：`SyncWorker` 入库管线通过 `MailPipelineCoordinator` 串联黑名单前置拦截、本地 SPF/DKIM/DMARC 启发式钓鱼检测、`.ics` 日程冲突计算、自动化规则引擎、联系人自动沉淀与 RFC3834 防循环休假回复；AI 网关强制经 5 步 `PrivacyGuard` 校验与正则脱敏后才发起 SSE 请求。
- **联系人对话聚合与引用剥离**：SQLite v13 新增 `message_participants` 物化表及写入/更新触发器，将邮件发件人、`to_json` 与 `cc_json` 同步展开为索引记录并回填存量邮件；回复草稿入队发件（`outbox.persistJob`）继承同账户父邮件的 `thread_id`、`in_reply_to` 与 `references_json`。SQLite v15/v16 新增反向标签覆盖索引 `idx_msg_labels_label`、窄摘要边表 `message_chat_digest(...) WITHOUT ROWID`（由无循环依赖叶子包 `internal/mailsignal` 在入库/发件时预计算自动信号、剥离引用预览与富排版标识，配正文变更失效触发器与带 8 MiB 预算及键集游标的低优回填）以及 `idx_msg_chat_recent`、`idx_msg_counts_cover`、`idx_msg_mb_recent` 覆盖索引。`internal/chatview` 列表查询通过 `idx_msg_chat_recent` 选出候选后仅读取 `messages` 正文之前的头部列与摘要边表（零溢出页穿透）；详情在全会话窄行完成去重、累计 `ccAdded` 与会话元数据聚合后按游标切页批量读取当页正文、附件与发件队列状态（仅首屏最新最多 5 条富排版气泡内联 HTML，其余经 `GetChatBubbleHTML` 按需读取并随外链图片拦截开关即时失效缓存）；`CollectUnreadMailIDs` 覆盖归档未读副本并排除非线程会话中的群聊邮件；`SyncWorker` 在零实际数据与标志变更的空轮询周期抑制冗余 `MailDelta` 广播。
- **全量历史回填与联系人定向回溯**：SQLite v14 新增 `full_sync_jobs` 表按账号持久化后台全量同步状态、是否包含垃圾邮件/废纸篓与断点进度。`SyncManager` 使用独立 2 槽信号量按文件夹优先级（`inbox` → `sent` → `archive` → `drafts`，可选追加 `spam` → `trash`）低优先级分段回填 IMAP/JMAP 历史邮件，不阻塞实时增量与 `IDLE`，每批前检查 512 MiB 可用磁盘空间并以 `IngestSourceBackfill` 静默入库（节流广播 `MailDelta` 与 `omnimail:sync:full-progress`）。对话视图由 `internal/chatview` 结合 `remote_mailboxes` 与 `full_sync_jobs` 评估历史完整度；按联系人定向回溯通过 IMAP `UID SEARCH`（`FROM`/`TO`/`CC` 去重）或 JMAP 过滤查询拉取缺失往来，且不改写 `remote_mailboxes.oldest_uid` 连续游标。
- **验证码管线**：增量收件首次入库后本地预筛，在有界异步槽中做本地提取或调用 Clairic（2.5 秒上限）；SQLite v12 的 `messages.otp_json` 条件更新成功后才广播 `omnimail:mail:otp-detected` 并分流桌面通知。Clairic 复用空间代理策略，每封仅一请求、一个 `text` 字段；服务端实际 Pass 数以 `usage.passes` 为准。`OtpService` 管理工作空间 Vault、连接测试和复制/已读回写；提取授权独立于 AI `PrivacyGuard`。
- **AI 邮件上下文与本地问答**：阅读区只提取当前邮件正文，可选附带主题；不读取邮件头、附件文件、文件名或预览。提问可附带本封邮件在同一隐私范围下的近期问答；旧版可能包含附件上下文的问答可在本地查看，但不自动重发。问答在流式生成成功后以整轮形式写入当前工作空间的 `ai_insights`，每封邮件保留最近 10 轮，写入后才发出完成事件。
- **保真邮件翻译**：阅读器独立授权，由 Go 直连默认免密翻译或用户选定的 BYOK 模型。两种引擎均执行敏感邮件分级守卫（高危钓鱼、PEM 私钥、垃圾箱/回收站及手动禁读永久硬拦截；验证码/密码重置软拦截允许用户单封脱敏放行并在发送前强制将验证码替换为 `[REDACTED_CODE]`，保留原文片段键用于 DOM 映射；含 `List-Unsubscribe` 等标准邮件头的订阅周报与纯概念提及长文不误判），仅按批发送当前邮件的可见文字和可选主题，不传 HTML、图片和附件。免费引擎强制脱敏，单批默认超时 8 秒；超时、短期限流和临时服务错误最多退避重试一次，`Retry-After` 超过 3 秒则提示稍后重试。设计稿的默认端点值 `https://api.bilibili.com/x/intl/translate/v2` 是预设标识，实际使用[官方 Index-Translate 公开接口](https://github.com/bilibili/Index-Translate/blob/main/README_zh.md#推理)；自定义端点不跨服务回退且不跟随重定向。
- **翻译检查点**：空间 SQLite v5 的 `mail_translations` 按邮件、目标语言、引擎及是否包含主题隔离，邮件删除时级联清理。旧库中同号的邮件修复记录迁入独立的 `mail_repair_history`。回填前检查内容摘要及敏感守卫，不恢复上次的临时放行。启动先报告去重后的总条数与已完成数，只把缺失段落交给引擎；每批校验、提交后经 Wails 推送增量。阅读器按工作空间、邮件和请求匹配，只更新文本，不注入模型生成的 HTML；取消保留已提交批次，完整命中不访问引擎。
- **Omni AI 邮件摘要与拟稿**：独立 Wails 入口均读取原文；摘要用界面语言，拟稿默认用原文语言，可在外文邮件选择中文。SQLite 分别合并两类字段，不覆盖对话，且仅摘要事务设置已摘要标记。阅读自动摘要默认关闭；开启后仅在显式打开邮件且面板展开时查缓存并防抖触发，不监听同步事件。仅自动纯摘要跳过逐次确认，仍强制执行总开关、敏感邮件守卫（自动摘要永不绕过软/硬拦截；手动摘要、拟稿与追问支持会话级单封脱敏放行并随时撤销，放行时无视本机 Ollama 豁免强制打码验证码）、正文裁剪和云端脱敏；拟稿与追问从不自动调用。
- **通讯录重复审阅**：同名、`+alias` 分组仅作为候选，组标识绑定当前成员；忽略结果和 `contact_aliases` 均保存在当前工作空间。批量合并在单个事务内重验候选、迁移备用邮箱并更新主联系人，不修改邮件。往来历史按主邮箱与备用邮箱精确匹配邮件参与者，新邮件同步优先更新备用邮箱的归属联系人。
- **邮件阅读与首次同步状态**：阅读器使用后端合并空间级配置、单封放行和钓鱼风险后的实际图片策略。授权码、手动 IMAP、浏览器 OAuth（收到回调即自动收起）及 WorkBuddy / Muse 智能体邮箱接入均统一汇入右下角 `ConnectSyncDock` 悬浮进度区，后台异步完成握手核验与首次拉取；OAuth 回调入库前强制复核发起时的活跃空间 ID 防跨空间写串，协议探测失败按 `failurePhase` 与 `actionKind` 精确区分配置缺失、浏览器取消与协议握手被拒（保持已授权步骤绿态并提供开启 IMAP / 管理微软主别名直达外链）；连接失败常驻支持点击回填原表单、证书指纹或完整 4 步探测报告，首次同步完成 3.5 秒自然淡出，敏感草稿凭据仅驻留内存并在入库、关闭或切空间/锁屏时立即清零。
- **Outlook 授权码兑换与 IMAP 诊断**：兑换授权码时显式重申浏览器已请求的权限，继续用 PKCE 且不提交客户端密钥。IMAP 失败步骤将排查建议与脱敏、限长的协议详情分开显示；开启 IMAP 是排查选项，不代表读到了邮箱端的开关状态。微软返回 `User is authenticated but not connected` 时，用户可确认主邮箱地址；兼容路径携带 `login_hint`、仅请求邮件与离线权限，并用该邮箱完成 IMAP/SMTP 核验，不依赖 ID Token 推断邮箱地址。
- **IMAP 探测定位**：在失败详情中注明服务器问候、认证命令或目录命令；连接或认证阶段在 TCP 建连后失败时，同时注明实际直连、代理隧道或回退直连路径。诊断不记录协议报文，也不改变探测顺序。
- **Outlook 发件回退**：收件依旧使用 Exchange IMAP。收到 SMTP `535 5.7.139` 且备用 SMTP 未通过时，用有效委托 `Mail.Send` 的独立 Microsoft Graph 令牌发件；不能取得 Graph 权限时保留仅收件。SQLite v7 记录发件路径，OAuth 令牌统一在工作区凭据盒内加密保存，串行处理 Exchange/Graph 刷新令牌轮换。Graph 仅向微软官方端点提交出站 MIME；密送头仅在 Graph HTTPS 请求中生成，基础 MIME 和 SMTP 投递保持不变。请求体上限 4 MiB；提交结果不确定时不自动重发。
- **空间级代理与 Gmail 发件回退**：`ProfileService` 校验并持久化三模式配置；`internal/sysproxy` 在切空间或保存后更新 IMAP、SMTP、OAuth 令牌请求、JMAP、AI、翻译和更新器的路由。自定义端点不接受明文账号密码，外部连接只经自定义代理，回环地址例外；未知邮箱域只预填服务器地址，不通过系统 DNS 执行 MX/SRV 发现。外部浏览器授权页遵循浏览器自己的网络设置。Gmail 的 HTTPS 兜底不绕过代理，也不因 SMTP 认证或证书错误降级；连接失败且尚未交付邮件时才换通道。SQLite v11 扩展 `accounts.send_mode`，保留 JMAP v10 数据与外键。Gmail API 上传现有 MIME 的副本，密送头仅加入出站请求，已发送副本由 Gmail 自动归档；上传后若未收到响应，不自动重发。
- **JMAP**：`internal/jmap` 处理 Session、成批 RPC、Blob、Submission 和 SSE，复用系统代理与 TLS 指纹校验。`internal/accounts` 将 JMAP 凭据存入独立的加密槽，并绑定远端账户 ID；SQLite v10 为账户和邮件新增协议字段，保留 v8/v9 的 MCP 迁移。SSE 只触发同步，游标在入库成功后提交；过期时重新查询离线窗口并核对已缓存的旧邮件。不支持 SSE 的账户继续轮询。复用发件队列和 MIME，提交结果不明确时停止自动重发。
- **本地日历与邀请**：SQLite v19 扩展 `calendar_events`、草稿邀请字段及范围索引，回填旧事件的原邮件关联，并兼容本地 Alpha 31 使用的早期日历 v18。IMAP/JMAP 共用 iCalendar 解析；同步先写邮件，提交后按 `(UID, account_id)` 应用版本更新、取消或受限回执。写信邀请的 MIME、发件任务和本地日程复用同一发件事务；AI 提取复用当前空间的隐私守卫及 BYOK 网关，候选与日历持久化分离。
- **窗口与开屏**：先恢复普通窗口的位置和尺寸，再在 WebView 运行时就绪后恢复上次的最大化状态。普通冷启动等待页面可见后播放开屏；显式静默启动和已运行窗口的托盘唤醒不重播。NSIS 全新安装时将组件页勾选的开机自启、静默驻留托盘及向导语言写入目标数据目录的初始 `preferences.json`（已有配置不覆盖），冷启动同步从 Windows `Run` 注册表识别 `--silent-tray` 参数；首次启动精简欢迎首屏仅确认外观主题、界面语言与单行协议留痕，避免与安装向导重复询问。
- **Windows 系统通知与单实例唤醒**：Wails 单实例判定早于数据目录、SQLite、凭据盒及空间后台服务。转发进程移交前台权限；针对 Wails v3 的隐藏消息窗口，回退使用有时限的 `WM_COPYDATA` 转发。主窗口先恢复 WebView2 显示，再请求置前；静默启动在首次可见且 WebView 就绪后恢复最大化。
- **通知跳转与隐私**：Windows 直接调用 WinRT（纯 Go、无 PowerShell 子进程），macOS 使用 `UNUserNotificationCenter`，Linux 通过 D-Bus `org.freedesktop.Notifications`（无会话总线时回退 `notify-send`）投递；运行时和安装器注册 `omnimail://` 与 `mailto:`。通知合并时取最新一封邮件的本地空间/账户/邮件 ID，激活参数不包含邮件元数据；测试及 MCP 通知只唤醒。冷启动和实时激活共享同一路径，受空间 PIN、服务端空间与账户校验约束；解锁后清除遮蔽筛选并定位，删除的邮件降级到收件箱。
- **BYOK 端点与密钥边界**：Go 统一解析模型发现、连通性测试和聊天请求的端点；官方预设不可覆盖，兼容网关密钥按空间、提供方及规范化端点隔离。模型发现按厂商协议请求并限制响应体和分页，不透传上游错误正文。测试使用临时表单值，不修改活动配置。
- **滚动视口**：应用基础样式隐藏原生滚动条，主要纵向区域统一使用 `FadeScroll`，原生文本域使用 `FadeTextarea`。视口与内容尺寸由 `ResizeObserver` 观察，滚动位置从原生事件读取；遮罩使用各面板主题变量，只在下方还有内容时显示。应用没有接管滚动输入，系统 PDF 查看器保留自己的交互。
- **Muse Mail 独立网页登录与只读边界**：`MuseMailService` 与 `internal/musemail` 独立于常规 IMAP/OAuth 体系运行。Windows 侧创建独占临时用户数据目录的原生沉浸暗色 WebView2 登录宿主（DWM 暗色标题栏/圆角、顶部 `30px` 原生 GDI 安全信任条、DPI 感知 `480×680` 智能偏左定位），禁用主机桥接、WebMessage 与 DevTools，按固定 HTTPS 官方认证域白名单限制导航，并通过轻量本地 Cookie 探测识别 `hatch_sess` 就绪后自动触发单次验证与自动关窗；Go 侧通过显式限定 `http/1.1` ALPN 且遵循环境变量与 Windows WinINet 注册表代理（HTTP `CONNECT` / `SOCKS5`）的 `uTLS` 拨号层，在同一 Noise XX + Protobuf WSS 连接上核验 `@muse.ai` 身份并串行执行只读白名单路由（单帧、分片聚合与累计响应边读边限），数据仅驻留当前活跃空间内存，切空间、PIN 锁屏、断开或退出时立即销毁连接、会话与临时目录，不写入 SQLite/CAS，也不进入统一收件箱、AI、规则或发件队列。
- **WorkBuddy Agent 邮箱原生 REST 边界**：`WorkBuddyMailService` 与 `internal/workbuddymail` 通过标准库 `net/http` 完成浏览器状态轮询授权、并发单飞 `401` 刷新重试、每日配额响应头提取、`bluemonday` HTML 净化、两步 `confirmation_token` 删除与 25MB 上限 Base64 流式附件解码另存；Token 套件仅加密保存在当前空间的 `secrets.vault`，不写入 `accounts` 表或 SMTP 发件通道。
- **本地 HTTP MCP 服务与发信审批边界**：`McpService` 与 `internal/mcpserver` 基于标准库 `net/http` 仅监听 `127.0.0.1:<port>` 提供 MCP Streamable HTTP（`2025-03-26` / `2024-11-05`）接口，严格校验 `Host`/`Origin` 防 DNS Rebinding、限制单请求体 `1 MiB`，并以常量时间比对绑定活跃空间的 `SHA-256` 密钥哈希（SQLite v8 `mcp_clients`）；空间非活跃、PIN 锁屏或紧急暂停时立即熔断拒绝。14 个 V1 工具严格排除 `MuseMail` 内存会话与任意本地路径挂附件，仅返回净化纯文本并对主题摘要与正文统一执行 `ClassifySensitiveMail`（硬拦截屏蔽、软拦截默认 `RedactOTPValues` 打码）；`send_draft` 按策略进入 `mcp_send_approvals`（10 分钟桌面审批卡 `McpSendApprovalDock`）或受每小时配额限制的受控直发，入队统一复用 `outbox_jobs` 且强制保留不少于 10 秒撤销窗口与无正文系统通知，`mcp_audit_logs` 仅保留最近 500 条脱敏摘要。
- **本机集成密钥与 API 边界**：SQLite v17 为 `mcp_clients` 新增接入方式及显式全邮箱标志。`/api/v1` 与 `/mcp` 同端口、共用鉴权和读取逻辑，但校验密钥入口；MCP 按授权筛选工具。元数据检索不会读正文命中或返回摘要，会话在查询和去重前按账号边界收窄。通讯录作为空间级资源单独授权；HTTP API 无任何写入接口。
