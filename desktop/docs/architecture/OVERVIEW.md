# 架构概览

### 写信选人和通讯录同步

每个工作空间可绑定一个 IMAP 邮箱。工作空间打开后，后台检查 SQLite 变更标记，定期拉取 `OmniMail Contact Sync` 目录中的加密增量。读完后按字段和集合合并，事务保存基线、游标和待确认批次，再追加到邮箱。工作空间关闭时取消请求。详见[通讯录同步协议](../decisions/ADR-008-contact-sync.md)。

写信选人窗口按工作空间载入本机联系人和分组，按发件邮箱匹配企业目录，确认时复核草稿、收件栏和备用地址。用户主动备份时，`ContactService` 校验空间和 IMAP 邮箱，`internal/contacts/backup` 在事务中读取联系人和分组，使用独立密码、随机盐和 Argon2id 派生密钥，以 AES-256-GCM 加密。明文上限 8 MiB。同步器复用账户代理、登录及文件夹操作互斥，通过 APPEND 写入专用目录。恢复按 UIDVALIDITY 与 UID 定位，用 BODY.PEEK 读取，经过解密和内容校验后在单个事务中合并。详见[使用说明](../development/ENTERPRISE_DIRECTORY.md)。

### 企业通讯录

263 企业目录的自动、手动和账户接入联网刷新已封停：协议无法验证目标身份且使用固定密钥，刷新入口在读取凭据或拨号前返回停用错误，不再包含可调用的 263EA 网络实现。

`internal/contacts/enterprise` 仍保留 `enterprise_directory` 与 `enterprise_members` 缓存结构，按工作空间和邮箱校验后读取本地名单、版本与更新时间。写信联想查询本地缓存并过滤拦截项，选人结果按最新草稿去重。桌面端目录界面跳过自动刷新、隐藏刷新按钮并持续展示停用说明，保留缓存名单、本机通讯录与分组来源。普通邮箱登录、收发和独立的 IMAP 通讯录同步不受影响。详见[企业通讯录](../development/ENTERPRISE_DIRECTORY.md)。

### 工作空间隔离与桌面体验

- 设置延迟保存（220ms）与主题过渡绑定发起空间：前端在定时器、过渡收尾和系统主题回调中核对活动空间并取消旧过渡，异步设置响应在发起和应用时携带空间 ID，旧空间的回调不会修改新空间设置、语言或主题；`ProfileService.UpdateAppSettings(profileID, patch)` 与 `ProfileManager.UpdateAppSettingsForProfile` 在写入前校验活动空间，切换空间后迟到的请求返回“活动空间已切换，请重新打开设置”，不串写新空间设置、外观或待保存补丁。
- 顶栏提供界面语言快捷切换、浅色/暗色主题分段切换和设置入口；工作空间头像按空间颜色与徽标显示。图片灯箱支持多图缩略条、棋盘格/浅灰/纯黑底板切换与透明图自动底板推荐，保留缩放、平移、旋转、复制与保存。联系人列表与分组成员列表按固定行高窗口化渲染，支持滚动、跨窗口选择与全选。

### 通讯录分组、vCard 与备份同步

`internal/groupname` 与 `internal/contactval` 统一分组和邮箱校验：新输入严格校验（分组 1 至 80 字符、邮箱格式与长度、联系人字段无控制字符且限长），历史数据保留超长分组、异常邮箱、NUL 备注与超长字段，避免个别旧记录导致整本通讯录无法备份或同步；实际发信仍经 `mailproto` 严格收件人校验。SQLite v37 合并已执行 v25/v36 空间中的分组大小写别名并保留旧长分组、空组和成员关系；v38 将备用邮箱表重建为完整地址主键，恢复与同步按完整地址小写身份查找/更新/删除联系人和别名，避免 NUL 截断比较导致误合并或误删。vCard 导入限量 10 MiB 并逐卡校验，异常卡片跳过；导出仅在用户明确选择目标后写入且不受列表 500 人分页限制。备份与增量同步按 Unicode 大小写折叠匹配分组和成员增删，旧异常数据可完整往返且不会静默丢失成员关系。详见[企业通讯录](../development/ENTERPRISE_DIRECTORY.md)。

### 账户网络与代理

- SQLite v18 `account_proxies` 保存账户级 `custom`（专用代理）与 `off`（强制直连）覆盖项，代理密码独立加密存储于当前空间 `secrets.vault`（`account:<id>:proxy_pass`），无记录即继承工作空间，随账户删除级联清理。路由注册表采用无锁库外 I/O 与代际计数，修改账户策略时仅撤销并重连该账户（含全量历史同步与待发队列唤醒）；修改空间全局代理时仅重连继承策略的账户。
- 邮件协议、后台全量与联系人历史回填、附件下载、OAuth 令牌刷新及 Gmail/Graph/JMAP 发件共用按账户的 TCP/HTTP 选路；专用模式严格阻断回退、忽略系统绕过列表且禁用本机 MX/SRV 邮箱域名发现。放行邮件外链图片时，`RestoreRemoteImagesProxied` 将 `<img data-omnimail-src>`、`data-omnimail-bg` 与 CSS `omnimail-css-url` 统一改写至 `/omnimail-remote-image/`（保留空格/圆括号百分号编码且避免双重反转义错配），由后端校验邮件归属与公网目标（禁内网/回环 SSRF、直连多 IP 优先 IPv4 并顺序回退、标准浏览器请求头防 CDN/WAF 误拦截、按二进制魔数识别 PNG/JPEG/GIF/WebP/AVIF/BMP/ICO/TIFF、严格 XML 白名单审计静态 SVG 并强制 `sandbox` CSP、拦截脚本/事件/外部引用与 HTML 错误页、剥离敏感头）并经所属账户代理（明文 `http://` 走标准 HTTP 代理转发）流式返回。OAuth 本机回调、外部浏览器自身登录页、Muse Mail、WorkBuddy 与应用级 AI/更新器不属于账户邮件协议连接。
- OAuth 唤起外部浏览器前对专用代理执行握手与鉴权预检（未就绪立即阻断打开浏览器）；`FlowOptions` 分离普通 `login_hint` 与 Outlook 主邮箱兼容模式以保留 OIDC 身份声明，Outlook 备用 SMTP 节点探测复用同一代理上下文。
- 代理不可达或路由切换撤销连接且确认零字节送出时，`outbox_jobs` 保持退避重试且不消耗重试预算；已提交但未收到最终确认的邮件不自动重发。

### 收件箱文件夹与自动归类

- PST 通过 `internal/mailimport/outlook` 只读遍历用户目录，按 MAPI 属性和传输头重建 MIME，复用本地批量导入、内容寻址存储与搜索。SQLite v33 用 `pst_folders` 保存本地树，用 `pst_messages` 关联内容指纹、批次及待确认的目标。显式上传时 `syncer.UploadPST` 复用账户代理和登录，先建目录，再逐封 APPEND。根据 UIDVALIDITY、UID 或目标目录的 Message-ID 查重并绑定，普通收信优先认领待确认记录。[PST 同步语义](../product/OUTLOOK_PST.md)

- SQLite v28 在 `imap_folders` 记录 IMAP 目录层级分隔符、可选性、子目录能力、可用状态和发现时间。`internal/mailfolders` 将完整 `LIST` 结果映射到按账户区分的稳定标识。客户端内重命名保留标识，并按服务器实际目录迁移邮件及排队操作。
- `MailService` 复用账户连接和代理进行目录操作。移动时事务内复核账户和目标，更新位置并写入 `imap_op_queue`。优先使用 `UID MOVE`。基础 IMAP 在 `UID COPY` 确认后单独排队给源 UID 添加 `\Deleted`，支持 UIDPLUS 时再执行 `UID EXPUNGE`。同步跳过待删除原件，避免全目录清除影响其他邮件。
- 移动成功后按 COPYUID 重绑后续操作。缺失映射时，目标目录按邮件标识认领原记录，缺少 Message-ID 时使用原件指纹。源 UID 消失且目标已先同步时，按同一邮箱、目标、邮件标识和原件指纹核对副本。
- `internal/rules` 对增量来信使用显式移动规则。邮件、命中记录和队列同事务提交。手动运行与预览共用当前工作空间已同步收件箱的匹配逻辑，按账号作用域过滤。重试耗尽后回退位置并通过 `MailDelta` 更新列表和未读数。详见[操作与视觉规范](../product/INBOX_FOLDERS.md)。

- SQLite v29 的 `smart_filing` 按账户保存收发开关和发信启用时间。`internal/mailfolders.Match` 在本机对目录名、主题和去引用后的正文片段做 NFKC 归一化匹配。智能归类复用检索预览、IMAP 操作队列与冲突回退。本机发送镜像绑定服务器 UID 时与入队一起提交。

### 历史邮件、图片与未回复提醒

- 文档预览共用附件下载和缓存。`/omnimail-preview/` 仅按当前空间和已缓存的附件 ID 读取，响应设置 `no-store`。PDF 由随应用分发的 PDF.js 在本机渲染，其他支持的格式由 `internal/documentread` 转成只读文本、表格和分页内容。ZIP 只列出文件清单，Office 内嵌图仅解析经过尺寸检查的包内 PNG 和 JPEG。预览文件上限为 48 MiB，解压体积上限为 96 MiB，非 PDF 内容最多展示 32 万字符、160 页或工作表、4 万个单元格，每张工作表最多 4000 行、100 列。

- SQLite v29 为列表增加按接收时间和邮件 ID 排序的复合索引。v31 的 `mail_folder_counts` 按账户、文件夹、未读和星标聚合，首次从存量邮件回填，以触发器同步增删和状态变化。导入按条数和正文大小分批写入，附件与原件保存在本地内容寻址存储中。旧邮件样式候选记入 `pending_html_repairs`，打开原信时读取对应原件。读取失败时保留标记。
- 附件缓存按文件哈希去重。配额清理和手动清理共用同一条路径，保护内嵌图、草稿引用和无法再次获取的附件。缓存配额为零表示不限。可在「设置 → 存储与数据」查看工作空间的实际占用。
- 阅读器限制图片可视宽度。写信编辑器通过单次事务批量调整本地正文图，保留引用、签名和图片源文件。构建 MIME 时只为宽于 640 像素且无指定宽度的正文内嵌图补充兼容宽度。
- SQLite v29 的 `reply_reminders` 以原信为键，按本机日历日存储到期时间。发送成功的回复和同账户已发副本的精确回复关系写入 `answered_messages` 并清除提醒。系统通知和应用内提示分别通过 `notified_at` 和 `shown_at` 去重。工作台先订阅事件再加载列表，即使后台在启动时已处理到期项，首次加载仍能领取应用内提示。

### 未读状态与通知

- SQLite v6 为未读作用域和 IMAP 待写回队列建立索引。全部已读在同一事务内选取实际未读 ID、更新邮件、重算会话并入队；撤销只针对返回的 ID。未确认的小批操作在事务内复核 50 封阈值，避免并发收信绕过确认。
- IMAP 每轮按序取最多 500 项，每个远端邮箱只选择一次，同类操作每 200 个 UID 压成区间；同一 UID 的相依操作保持顺序。同步检查最近 120 封及最多 240 封历史未读邮件，且不会用服务器旧标志覆盖本地待发送的操作；`IDLE` 实时唤醒在已初始化收件箱后仅快速同步 `INBOX`，所有控制/标志命令均受命令级超时保护并在超时后主动断开半开连接。
- 多账号后台同步由全局 4 槽并发信号量与单批 20 MiB 报文体积上限约束；CAS 层复用包级并发安全 `zstd` 编解码器，SQLite 连接限制页缓存上限，列表分页采用 `1 + 2` 批量查询（不传正文与原始头），发件调度器按最近到期定时与入队信号按需唤醒。
- 入库提交后，只有增量新增的收件箱邮件可进入自动回复；通知还要求最终未读、规则未静默且系统通知设置已开启。Windows 在 1.8 秒窗口内聚合，不传正文。标为已读时按范围清理待弹队列，切换空间则全部清理。

仓库根目录统一管理跨端入口与 CI 工作流，各端（`desktop/`、`android/`、`ios/`）独立维护各自的源码与 `docs/` 文档系统。`desktop/` 是纯 Go 零 CGO 桌面后端模块，`desktop/frontend/` 是 React 19 + TypeScript 5.9 前端模块，支持 Windows 10/11 (x64)、macOS 12+ Universal 与主流 Linux 桌面 (`amd64` / `arm64`)。

```text
React 19 工作台 (src/services/backendClient.ts)
  → Wails v3 TypeScript 强类型绑定 & 异步事件总线 (omnimail:*)
  → desktop/main.go 注册的 14 个 Go Services + 受控本地媒体流 (/omnimail-cid/, /omnimail-attachment/, /omnimail-remote-image/)
  → internal/{profilemgr, accounts, oauth, mailproto, syncer, search, outbox, contacts, rules, ai, security, diagnostics, storage, musemail, workbuddymail, mcpserver, calendar, agentharness, updater}
  → %APPDATA%\OmniMail\bootstrap.json → getDataDir()\profiles\<profileId>\{mail.db, secrets.vault, settings.json, blobs/}
```

- **14 个可信边界 Wails v3 Service**：`DesktopService`、`ProfileService`、`AccountService`、`MailService`、`ComposeService`、`ContactService`、`RuleService`、`AiService`、`DiagnosticService`、`MuseMailService`、`WorkBuddyMailService`、`McpService`、`CalendarService`、`AgentService`；所有外部输入、网络协议交互、文件读写与凭据加解密均收敛在 Go 侧完成。
- **无云登录本地多空间与存储隔离**：每个本地空间拥有独立 `mail.db`（`modernc.org/sqlite` WAL + 外键 + FTS5 `trigram`）、独立 DPAPI 加密 `secrets.vault` 与独立 CAS 目录（`blobs/raw/*.eml.zst`、`blobs/attachments/`）；目录迁移或 ZIP 备份前自动暂停后台 `SyncWorker` 并执行 `PRAGMA wal_checkpoint(TRUNCATE)`。
- **双连接同步管线与安全闭环**：`SyncWorker` 入库管线通过 `MailPipelineCoordinator` 串联黑名单前置拦截、本地 SPF/DKIM/DMARC 启发式钓鱼检测、`.ics` 日程冲突计算、自动化规则引擎、联系人自动沉淀与 RFC3834 防循环休假回复；AI 网关强制经 5 步 `PrivacyGuard` 校验与正则脱敏后才发起 SSE 请求。
- **联系人对话聚合与引用剥离**：SQLite v13 新增 `message_participants` 物化表及写入/更新触发器，将邮件发件人、`to_json` 与 `cc_json` 同步展开为索引记录并回填存量邮件；回复草稿入队发件（`outbox.persistJob`）继承同账户父邮件的 `thread_id`、`in_reply_to` 与 `references_json`。SQLite v15/v16 新增反向标签覆盖索引 `idx_msg_labels_label`、窄摘要边表 `message_chat_digest(...) WITHOUT ROWID`（由无循环依赖叶子包 `internal/mailsignal` 在入库/发件时预计算自动信号、剥离引用预览与富排版标识，配正文变更失效触发器与带 8 MiB 预算及键集游标的低优回填）以及 `idx_msg_chat_recent`、`idx_msg_counts_cover`、`idx_msg_mb_recent` 覆盖索引。`internal/chatview` 列表查询通过 `idx_msg_chat_recent` 选出候选后仅读取 `messages` 正文之前的头部列与摘要边表（零溢出页穿透）；详情在全会话窄行完成去重、累计 `ccAdded` 与会话元数据聚合后按游标切页批量读取当页正文、附件与发件队列状态（仅首屏最新最多 5 条富排版气泡内联 HTML，其余经 `GetChatBubbleHTML` 按需读取并随外链图片拦截开关即时失效缓存）；`CollectUnreadMailIDs` 覆盖归档未读副本并排除非线程会话中的群聊邮件；`SyncWorker` 在零实际数据与标志变更的空轮询周期抑制冗余 `MailDelta` 广播。
- **全量历史回填与联系人定向回溯**：SQLite v14 新增 `full_sync_jobs` 表按账号持久化后台全量同步状态、是否包含垃圾邮件/废纸篓与断点进度。`SyncManager` 使用独立 2 槽信号量按文件夹优先级（`inbox` → `sent` → `archive` → `drafts`，可选追加 `spam` → `trash`）低优先级分段回填 IMAP/JMAP 历史邮件，不阻塞实时增量与 `IDLE`，每批前检查 512 MiB 可用磁盘空间并以 `IngestSourceBackfill` 静默入库（节流广播 `MailDelta` 与 `omnimail:sync:full-progress`）。对话视图由 `internal/chatview` 结合 `remote_mailboxes` 与 `full_sync_jobs` 评估历史完整度；按联系人定向回溯通过 IMAP `UID SEARCH`（`FROM`/`TO`/`CC` 去重）或 JMAP 过滤查询拉取缺失往来，且不改写 `remote_mailboxes.oldest_uid` 连续游标。
- **验证码管线**：增量收件首次入库后本地预筛，在有界异步槽中做本地提取或调用 Clairic（2.5 秒上限）；SQLite v12 的 `messages.otp_json` 条件更新成功后才广播 `omnimail:mail:otp-detected` 并分流桌面通知。Clairic 复用空间代理策略，每封仅一请求、一个 `text` 字段；服务端实际 Pass 数以 `usage.passes` 为准。`OtpService` 管理工作空间 Vault、连接测试和复制/已读回写；提取授权独立于 AI `PrivacyGuard`。
- **AI 邮件上下文与本地问答**：阅读区只提取当前邮件正文，可选附带主题；不读取邮件头、附件文件、文件名或预览。提问可附带本封邮件在同一隐私范围下的近期问答；旧版可能包含附件上下文的问答可在本地查看，但不自动重发。问答在流式生成成功后以整轮形式写入当前工作空间的 `ai_insights`，每封邮件保留最近 10 轮，写入后才发出完成事件。
- **保真邮件翻译**：阅读器独立授权，由 Go 直连默认免密翻译或用户选定的 BYOK 模型。两种引擎均执行敏感邮件分级守卫（高危钓鱼、PEM 私钥、垃圾箱/回收站及手动禁读永久硬拦截；验证码/密码重置软拦截允许用户单封脱敏放行并在发送前强制将验证码替换为 `[REDACTED_CODE]`，保留原文片段键用于 DOM 映射；含 `List-Unsubscribe` 等标准邮件头的订阅周报与纯概念提及长文不误判），仅按批发送当前邮件的可见文字和可选主题，不传 HTML、图片和附件。免费引擎强制脱敏，单批默认超时 8 秒；超时、短期限流和临时服务错误最多退避重试一次，`Retry-After` 超过 3 秒则提示稍后重试。设计稿的默认端点值 `https://api.bilibili.com/x/intl/translate/v2` 是预设标识，实际使用[官方 Index-Translate 公开接口](https://github.com/bilibili/Index-Translate/blob/main/README_zh.md#推理)；自定义端点不跨服务回退且不跟随重定向。
- **翻译检查点**：空间 SQLite v5 的 `mail_translations` 按邮件、目标语言、引擎及是否包含主题隔离，邮件删除时级联清理。旧库中同号的邮件修复记录迁入独立的 `mail_repair_history`。回填前检查内容摘要及敏感守卫，不恢复上次的临时放行。启动先报告去重后的总条数与已完成数，只把缺失段落交给引擎；每批校验、提交后经 Wails 推送增量。阅读器按工作空间、邮件和请求匹配，只更新文本，不注入模型生成的 HTML；取消保留已提交批次，完整命中不访问引擎。
- **Omni AI 邮件摘要与拟稿**：独立 Wails 入口均读取原文；摘要用界面语言，拟稿默认用原文语言，可在外文邮件选择中文。SQLite 分别合并两类字段，不覆盖对话，且仅摘要事务设置已摘要标记。`ReaderAi` 在主题下承载单封操作，`MailQuestion` 挂载到阅读区浮层。阅读自动摘要默认关闭，启用并展开摘要后对随后显式打开的邮件先查缓存、再防抖 300 ms。快捷分析使用 `AskMailStream` 的 `analysisOnly` 模式，跳过历史加载和问答写入。常规问答继续按邮件保存。仅自动纯摘要跳过逐次确认，仍强制执行总开关、敏感邮件守卫（自动摘要永不绕过软/硬拦截；手动摘要、拟稿与追问支持会话级单封脱敏放行并随时撤销，放行时无视本机 Ollama 豁免强制打码验证码）、正文裁剪和云端脱敏；拟稿与追问从不自动调用。
- **Omni AI 共享范围**。工作空间 `settings.json` 持久化字段开关，`aiIncludeSenderAndAttachments` 继续仅表示主题。Go 在单封隐私检查通过后按需匹配联系人主地址、别名及邮件显示名，收件、抄送各最多读取前 50 项，姓名限 80 字符。优先级限高、普通、低。`AskMailStream` 按共享范围筛选历史，旧版仅有主题标记的问答按旧范围匹配。手动写信、翻译、验证码和智能体使用各自的数据路径。
- **通讯录重复审阅**：同名、`+alias` 分组仅作为候选，组标识绑定当前成员；忽略结果和 `contact_aliases` 均保存在当前工作空间。批量合并在单个事务内重验候选、迁移备用邮箱并更新主联系人，不修改邮件。往来历史按主邮箱与备用邮箱精确匹配邮件参与者，新邮件同步优先更新备用邮箱的归属联系人。
- **邮件阅读与首次同步状态**：阅读器使用后端合并空间级配置、单封放行和钓鱼风险后的实际图片策略。授权码、手动 IMAP、浏览器 OAuth（收到回调即自动收起）及 WorkBuddy / Muse 智能体邮箱接入均统一汇入右下角 `ConnectSyncDock` 悬浮进度区，后台异步完成握手核验与首次拉取；OAuth 回调入库前强制复核发起时的活跃空间 ID 防跨空间写串，协议探测失败按 `failurePhase` 与 `actionKind` 精确区分配置缺失、浏览器取消与协议握手被拒（保持已授权步骤绿态并提供开启 IMAP / 管理微软主别名直达外链）；连接失败常驻支持点击回填原表单、证书指纹或完整 4 步探测报告，首次同步完成 3.5 秒自然淡出，敏感草稿凭据仅驻留内存并在入库、关闭或切空间/锁屏时立即清零。
- **Outlook 授权码兑换与 IMAP 诊断**：兑换授权码时显式重申浏览器已请求的权限，继续用 PKCE 且不提交客户端密钥。IMAP 失败步骤将排查建议与脱敏、限长的协议详情分开显示；开启 IMAP 是排查选项，不代表读到了邮箱端的开关状态。微软返回 `User is authenticated but not connected` 时，用户可确认主邮箱地址；兼容路径携带 `login_hint`、仅请求邮件与离线权限，并用该邮箱完成 IMAP/SMTP 核验，不依赖 ID Token 推断邮箱地址。
- **IMAP 探测定位**：在失败详情中注明服务器问候、认证命令或目录命令；连接或认证阶段在 TCP 建连后失败时，同时注明实际直连、代理隧道或回退直连路径。诊断不记录协议报文，也不改变探测顺序。
- **Outlook 发件回退**：收件依旧使用 Exchange IMAP。收到 SMTP `535 5.7.139` 且备用 SMTP 未通过时，用有效委托 `Mail.Send` 的独立 Microsoft Graph 令牌发件；不能取得 Graph 权限时保留仅收件。SQLite v7 记录发件路径，OAuth 令牌统一在工作区凭据盒内加密保存，串行处理 Exchange/Graph 刷新令牌轮换。Graph 仅向微软官方端点提交出站 MIME；密送头仅在 Graph HTTPS 请求中生成，基础 MIME 和 SMTP 投递保持不变。请求体上限 4 MiB；提交结果不确定时不自动重发。
- **空间级代理与 Gmail 发件回退**：`ProfileService` 校验并持久化三模式配置；`internal/sysproxy` 在切空间或保存后更新 IMAP、SMTP、OAuth 令牌请求、JMAP、AI、翻译和更新器的路由。自定义端点不接受明文账号密码，外部连接只经自定义代理，回环地址例外；未知邮箱域只预填服务器地址，不通过系统 DNS 执行 MX/SRV 发现。外部浏览器授权页遵循浏览器自己的网络设置。Gmail 的 HTTPS 兜底不绕过代理，也不因 SMTP 认证或证书错误降级；连接失败且尚未交付邮件时才换通道。SQLite v11 扩展 `accounts.send_mode`，保留 JMAP v10 数据与外键。Gmail API 上传现有 MIME 的副本，密送头仅加入出站请求，已发送副本由 Gmail 自动归档；上传后若未收到响应，不自动重发。
- **JMAP**：`internal/jmap` 处理 Session、成批 RPC、Blob、Submission 和 SSE，复用系统代理与 TLS 指纹校验。`internal/accounts` 将 JMAP 凭据存入独立的加密槽，并绑定远端账户 ID；SQLite v10 为账户和邮件新增协议字段，保留 v8/v9 的 MCP 迁移。SSE 只触发同步，游标在入库成功后提交；过期时重新查询离线窗口并核对已缓存的旧邮件。不支持 SSE 的账户继续轮询。复用发件队列和 MIME，提交结果不明确时停止自动重发。
- **日历与待办联动**：SQLite v24 为每个空间的 calendar_events 增加 completed_at。日历和待办共用时间区间查询与变更事件。完成和恢复以当前空间、账户 ID、日程 UID 定位，独立于邀请答复状态。普通与重复日程完成后均不领取提醒，恢复后按原规则在到期窗口提醒；相同 UID 跨邮箱跳转按账户 ID 与 UID 精确匹配。详见[日历与待办](../product/calendar.md)。
- **重复邀请与提醒**。SQLite v32 为 `calendar_events` 增加 `schedule_json`，保存日级及以上的重复规则和相对开始时间的显示提醒。桌面日历按窗口展开，全天日期用 UTC 零点存储，提醒按本机时区计算。`pending_invite_repairs` 登记升级前的候选邮件，后台分批或读信时从原件恢复，事务中复核账户、原件和邮件状态，复用邀请版本及组织者校验。
- **本地日历与邀请**：SQLite v19 扩展 `calendar_events`、草稿邀请字段及范围索引，回填旧事件的原邮件关联，并兼容本地 Alpha 31 使用的早期日历 v18。IMAP/JMAP 共用 iCalendar 解析；同步先写邮件，提交后按 `(UID, account_id)` 应用版本更新、取消或受限回执。写信邀请的 MIME、发件任务和本地日程复用同一发件事务；AI 提取复用当前空间的隐私守卫及 BYOK 网关，候选与日历持久化分离。
- **窗口与开屏**：先恢复普通窗口的位置和尺寸，再在 WebView 运行时就绪后恢复上次的最大化状态。`GetBootstrapState` 仅做 O(1) 卷可用空间探测（全目录体积递归统计延迟至显式调用 `GetStorageInfo`），配合 SQLite v21 `idx_msg_acc_size_cover` / `idx_att_msg_ready_size` 覆盖索引单次 `GROUP BY` 聚合与单账号按主键查询消除冷启动正文溢出页扫描；普通冷启动等待页面可见后播放开屏，并在满足最小品牌时长与首屏空间/账户/主列表真实水合就绪（含 4s 安全上限与未注水态骨架屏防误闪）后同步揭幕；显式静默启动和已运行窗口的托盘唤醒不重播。NSIS 全新安装时将组件页勾选的开机自启、静默驻留托盘及向导语言写入目标数据目录的初始 `preferences.json`（已有配置不覆盖），冷启动同步从 Windows `Run` 注册表识别 `--silent-tray` 参数；首次启动精简欢迎首屏仅确认外观主题、界面语言与单行协议留痕，避免与安装向导重复询问。
- **Windows 系统通知、单实例与跨端 `mailto:` 协议唤醒**：Wails 单实例判定早于数据目录、SQLite、凭据盒及空间后台服务；macOS 额外监听 `ApplicationLaunchedWithUrl`（`kAEGetURL`）与 `ApplicationOpenedWithFile` 并经 `handleExternalOpenArg` 统一合并冷启动载荷或单通道推送 `omnimail:desktop:intent`，前端按 RFC 6068 解析并一次性原子创建预填草稿（含 PIN 锁屏挂起与 0 邮箱引导）。转发进程移交前台权限；针对 Wails v3 的隐藏消息窗口，回退使用有时限的 `WM_COPYDATA` 转发。主窗口先恢复 WebView2 显示，再请求置前；静默启动在首次可见且 WebView 就绪后恢复最大化。
- **通知跳转与隐私**：Windows 启动时绑定 `SetCurrentProcessExplicitAppUserModelID("OmniMail")`，直接调用 WinRT（纯 Go、无 PowerShell 子进程）并通过 `CustomActivator` CLSID（`LocalServer32` + 独立 MTA 线程 `CoRegisterClassObject` 实现纯 Go `IClassFactory`/`INotificationActivationCallback`）在进程内直接接收 Toast 前台激活并拉起窗口（未运行时由 COM 冷启动唤醒）；NSIS 安装完成与静默更新统一经 `explorer.exe` 降权启动避免管理员完整性级别隔离，同时通过 `ChangeWindowMessageFilterEx` 放行跨完整性级别 `WM_COPYDATA` 并支持 `--toast-com-activator` 轻量 COM 中继，且保留 `omnimail://` 与 `mailto:` 注册；主窗口唤醒结合 `ShowWindow`、`AttachThreadInput` 与 Z-Order 轻推确保置前。macOS 使用 `UNUserNotificationCenter`，Linux 通过 D-Bus `org.freedesktop.Notifications`（无会话总线时回退 `notify-send`）投递。通知合并时取最新一封邮件的本地空间/账户/邮件 ID，激活参数不包含邮件元数据；测试及 MCP 通知只唤醒。冷启动和实时激活共享同一路径，受空间 PIN、服务端空间与账户校验约束；解锁后清除遮蔽筛选并定位，删除的邮件降级到收件箱。
- **BYOK 端点与密钥边界**：Go 统一解析模型发现、连通性测试和聊天请求的端点；官方预设不可覆盖，兼容网关密钥按空间、提供方及规范化端点隔离。模型发现按厂商协议请求并限制响应体和分页，不透传上游错误正文。测试使用临时表单值，不修改活动配置。
- **滚动视口**：固定高度容器为长内容保留独立纵向滚动区。`FadeScroll` 在内容溢出时显示悬浮滑块，支持滚轮、键盘、点击轨道和拖动。`ResizeObserver` 跟踪内容与视口变化。独立列表和 `FadeTextarea` 文本域使用原生滚动条，底部渐隐只在下方还有内容时出现。
- **Muse Mail 独立网页登录与只读边界**：`MuseMailService` 与 `internal/musemail` 独立于常规 IMAP/OAuth 体系运行。Windows 侧创建独占临时用户数据目录的原生沉浸暗色 WebView2 登录宿主（DWM 暗色标题栏/圆角、顶部 `30px` 原生 GDI 安全信任条、DPI 感知 `480×680` 智能偏左定位），禁用主机桥接、WebMessage 与 DevTools，按固定 HTTPS 官方认证域白名单限制导航，并通过轻量本地 Cookie 探测识别 `hatch_sess` 就绪后自动触发单次验证与自动关窗；Go 侧通过显式限定 `http/1.1` ALPN 且遵循环境变量与 Windows WinINet 注册表代理（HTTP `CONNECT` / `SOCKS5`）的 `uTLS` 拨号层，在同一 Noise XX + Protobuf WSS 连接上核验 `@muse.ai` 身份并串行执行只读白名单路由（单帧、分片聚合与累计响应边读边限），数据仅驻留当前活跃空间内存，切空间、PIN 锁屏、断开或退出时立即销毁连接、会话与临时目录，不写入 SQLite/CAS，也不进入统一收件箱、AI、规则或发件队列。
- **WorkBuddy Agent 邮箱原生 REST 边界**：`WorkBuddyMailService` 与 `internal/workbuddymail` 通过标准库 `net/http` 完成浏览器状态轮询授权、并发单飞 `401` 刷新重试、每日配额响应头提取、`bluemonday` HTML 净化、两步 `confirmation_token` 删除与 25MB 上限 Base64 流式附件解码另存；Token 套件仅加密保存在当前空间的 `secrets.vault`，不写入 `accounts` 表或 SMTP 发件通道。
- **本地 HTTP MCP 服务与发信审批边界**：`McpService` 与 `internal/mcpserver` 基于标准库 `net/http` 仅监听 `127.0.0.1:<port>` 提供 MCP Streamable HTTP（`2025-03-26` / `2024-11-05`）接口，严格校验 `Host`/`Origin` 防 DNS Rebinding、限制单请求体 `1 MiB`，并以常量时间比对绑定活跃空间的 `SHA-256` 密钥哈希（SQLite v8 `mcp_clients`）；空间非活跃、PIN 锁屏或紧急暂停时立即熔断拒绝。外部 V1 工具严格排除 `MuseMail` 内存会话与任意本地路径挂附件，仅返回净化纯文本并对主题摘要与正文统一执行 `ClassifySensitiveMail`（硬拦截屏蔽、软拦截默认 `RedactOTPValues` 打码）；`send_draft` 按策略进入 `mcp_send_approvals`（10 分钟桌面审批卡 `McpSendApprovalDock`）或受每小时配额限制的受控直发，入队统一复用 `outbox_jobs` 且强制保留不少于 10 秒撤销窗口与无正文系统通知，`mcp_audit_logs` 仅保留最近 500 条脱敏摘要。
- **本机集成密钥与 API 边界**：SQLite v17 为 `mcp_clients` 新增接入方式及显式全邮箱标志。`/api/v1` 与 `/mcp` 同端口、共用鉴权和读取逻辑，但校验密钥入口；MCP 按授权筛选工具。元数据检索不会读正文命中或返回摘要，会话在查询和去重前按账号边界收窄。通讯录作为空间级资源单独授权；HTTP API 无任何写入接口。
- **多智能体统一驱动与会话临时 MCP 遥控边界**：SQLite v20 新增 `agent_sessions` 与 `agent_turns` 按空间保存多轮对话与工具轨迹，`AppSettings` 扩展 `agentActiveEngine`、`agentCredentialMode` 与严格拒绝根盘/UNC/敏感系统目录的 `agentKnowledgeDir`。`internal/agentharness` 通过 `CodexDriver`（`codex app-server` JSON-RPC）、`AntigravityDriver`（`agy acp` 协议自动拒绝非 `omnimail` 权限请求）与 `ClaudeDriver`（`claude -p stream-json` + `--strict-mcp-config` 0600 临时配置与原生写盘/Shell 工具黑名单）统一纳管子进程，Windows 绑定 `JobObject`（`KILL_ON_JOB_CLOSE` + `CREATE_NO_WINDOW`）、Unix 启用独立进程组并将 `cwd` 锁定于只读知识库或空沙箱目录。每轮对话由 `mcpserver.IssueInternalAgentTurnLease` 签发纯内存临时 Bearer 令牌（外置 `McpEnabled=false` 时自动在 `127.0.0.1:0` 拉起仅接受临时令牌的内部回环监听，不放行外部持久密钥；切空间/锁屏/回合结束瞬时吊销），固定强制 `AllowOTPPlaintext=false` 与 `SendPolicyApproval`，并通过新增 `get_workspace_context`、`ui_navigate`、`ui_open_compose_prefill`、`ui_highlight_messages`、`list_calendar_events`、`upsert_calendar_event` 六项工具配合 `useAgentUiBridge` 完成跨屏可视化协同与全量审计。

### 桌面智能体资料与协作窗

- 当前工作空间的临时会话按需读取全部业务类别。工具目录与实际查询复用权限判断。`read_business_data` 使用固定字段和参数化条件，支持按资源、邮箱、ID 和游标读取。外部连接另行签发权限。
- `SearchReferences` 提供本地候选，发给驱动的引用只携带类型、ID 和必要的邮箱标识。普通发起和排队提交均使用本轮快照，手动选择优先于当前视图。`SteerWithReferences` 可向运行中的 Codex 补充新目标。
- 邮件附件按记录 ID 解析归属，复用附件缓存、原始邮件及 IMAP/JMAP 下载通道。`internal/documentread` 在本地提取文字，支持按字符续读和文件摘要校验。图片可按原始坐标裁剪，其他文件可按字节续读。知识库使用 `os.Root` 约束相对路径。
- `omnimail:agent:activity` 按空间、会话、回合和调用 ID 在内存中传递开始、结束与有限预览。独立的 `AgentToolTrace` 记录审计状态。结束回合、锁定或切换工作空间时取消关联读取。
- Wails 业务事件总线向主窗口定向分发事件。`/?window=agent-companion` 单独挂载轻量视图，主窗口按递增序号下发状态，展开后传递当前选中项预览和步骤列表。Go 端按调用窗口、空间生命周期和回合校验操作。窗口先隐藏，收到首帧尺寸后按显示器工作区定位并置顶。锁定或切换空间时销毁窗口，仅将拖动坐标写入 `agent-companion.json`。

### Codex 会话与外部插件

SQLite v27 按工作空间保存 `agent_automations` 和 `agent_automation_runs`。v35 为早期工作空间补齐提案来源 `proposed_by`，已有任务的来源默认为空，待确认提案须禁用且未排期。定时计划的推进与任务入队同事务完成。匹配的增量来信随原信入库，按任务及账户内的邮件标识去重。`AgentService` 在工作空间上下文中依次领取任务，为每次运行创建独立 Codex 会话，来信上下文固定到原信。单次超时为 15 分钟。插件工具 `propose_automation` 使用独立权限，提交的任务等待用户在桌面端确认。[自动化接入](../development/LOCAL_INTEGRATIONS.md#定时和来信自动化)

`AgentService` 按当前空间的本地会话 ID 取回 Codex 线程 ID。`internal/agentharness` 按线程、回合和输出项合并流式事件。SQLite v26 新增 `agent_sessions.archived` 和 `agent_turns.progress_json`，用于保存归档状态、计划与用量。问题、补充指令等待状态和临时授权随回合结束释放。前端队列驻留在当前工作空间内存中，排队时的选中项仅绑定到本轮 MCP 授权，实际取信时重新检查邮件和邮箱权限。

外部客户端由 `internal/mcpbridge` 提供本机 stdio 入口。主程序在初始化 Wails 前识别 `--omnimail-mcp-stdio`，按连接 ID 加载系统保护的授权，访问回环 MCP 服务。详细取舍见 [ADR-007](../decisions/ADR-007-local-agent-plugins.md)。
