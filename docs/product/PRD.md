# 产品范围

OmniMail 是一款开源、无云端登录、本地优先（Local-First）的多源统一桌面邮件工作台（支持 Windows 10/11 x64、macOS 12+ Universal 与主流 Linux `amd64`/`arm64` 桌面）。

## 当前已实现验收范围

- **全量历史邮件同步与对话联系人定向补齐（#48）**：「设置 → 同步与网络」离线历史缓存窗口扩展为 `30 天 / 90 天 / 180 天 / 最近 1 年 / 全部历史` 并与后端账号同步实时联动；支持按账号或一键全量在后台低优先级分段拉取远端全部历史邮件（IMAP + JMAP，可选包含垃圾邮件与废纸篓，跨重启断点续传，静默入库不弹通知），顶栏同步浮层实时展示后台补齐进度与暂停/继续操作；「对话收件箱」会话流顶部自动感知本地历史是否完整，支持一键按联系人（含别名与群聊参与者）从服务器精准补齐更早往来邮件而不破坏文件夹连续回填游标。

- **联系人对话视图与聊天闭环（#17）**：左侧导航栏「统一收件箱」下方新增「对话收件箱」一级入口（支持 `Alt+V` 快捷键切换，并可在「设置 → 常规 → 外观与界面」配置启动默认邮件视图）。对话模式关联 `contacts` 与 `contact_aliases` 将同一联系人的多个邮箱自动归并为单一会话，自动剥离中英文历史引用与尾部签名并支持按需内联展开原邮件安全 HTML；3 人及以上邮件自动升级为「多人讨论」群聊（含 `2×2` 头像网格与新增抄送提示），`noreply` 与退订头邮件自动收纳至「通知订阅」；底部悬浮胶囊回复框支持发件身份切换、`In-Reply-To` 锚点续回、流内新建话题与 AI 待回复事项勾选带入草稿。

- **新邮件验证码**：在「设置 → AI 助手 → 验证码智能提取」单独启用（默认关闭）。支持纯本地和 Cloudflare Clairic 两种引擎，合格邮件可直接在浮层、列表和阅读区复制；过期后禁用复制。详见[隐私边界与设置](mail-otp.md)。

- **Fastmail 与通用 JMAP 邮箱**：Fastmail 使用预填官方端点和 API 令牌；Stalwart、Cyrus 等兼容服务可自动发现或填写 HTTPS Session 地址，支持 Bearer Token / Basic Auth。账户接入后支持统一收件、历史回填、附件下载和离线邮件操作；如提供 JMAP Submission 则可从 OmniMail 发信。启用实时推送时优先使用 SSE；不可用时后台定时轮询。

- **作用域全部已读**：列表顶栏、文件夹/账户右键、命令面板和 `Ctrl+Shift+A` 共用同一操作。1–50 封直接执行，超过 50 封先确认；6 秒内可撤销，只恢复本次实际改过的邮件。首次接入、UID 重建和历史回填不弹新邮件通知，也不发送休假回复。

- **无登录本地多空间与安全存储**：支持多独立本地空间（`profiles/<id>/`）自由切换与物理目录隔离、Argon2id 空间 PIN 锁、三平台系统级加密凭据盒（Windows DPAPI / macOS Keychain / Linux Freedesktop Secret Service 保护 `secrets.vault`）、SQLite WAL 本地关系库与 Zstd 压缩 CAS 内容寻址存储（`blobs/raw/*.eml.zst`、`blobs/attachments/`）。
- **10 家服务商预设与 PKCE OAuth2 / 授权码接入**：内置 Gmail（含 OAuth2 与 16 位应用专用密码去空格回退）、Outlook、QQ、网易（含 RFC2971 `ID` 握手）、iCloud、Yahoo、Yandex、韩国 Naver（`@naver.com`）、Linux.do 与通用企业 IMAP/SMTP，提供 4 阶段（DNS/TLS/IMAP/SMTP）连接探测报告。
- **Outlook 收发能力分离**：IMAP 收件正常但微软明确禁用 SMTP 认证时，优先使用 Microsoft Graph 发信；无 Graph 发件权限或验证暂不可用时仍可接入，仅同步收件并提示重新授权。
- **网络代理与 Gmail 发信**：「设置 → 同步与网络」支持跟随系统、自定义 HTTP CONNECT / SOCKS5 和强制直连。自定义代理失败时外部服务不直连；接入探测失败可从诊断直接进入代理设置。Gmail 默认使用 SMTP 465，遇到网络阻断尝试 587 STARTTLS；OAuth 账户在两端口不可用时可用 Gmail API（HTTPS 443）发信，应用专用密码仅支持 SMTP。使用自己的 Google OAuth 客户端时，需在相应 Google Cloud 项目启用 Gmail API。
- **Meta Muse Mail（`@muse.ai`）独立网页登录与原生只读接入**：零外部 Python/`muse-cli` 依赖，通过隔离临时用户数据目录的原生 WebView2 登录窗口完成官方认证，由 Go 后端同连接核验 `@muse.ai` 身份并经加密 WSS 只读浏览会话与纯文本正文；不混入常规 IMAP 账户表、统一收件箱、发件人选择器、规则或 AI 管道，切空间/锁屏/断开即刻清空。
- **腾讯 WorkBuddy Agent 邮箱原生接入**：零外部 CLI/Node/Electron 依赖，通过系统默认浏览器完成官方授权轮询登录，由 Go 原生 REST 客户端管理单飞自动续期、收发记录分页与搜索、`bluemonday` HTML 净化阅读、25MB 上限原生另存附件与两步令牌确认删除；凭据按活跃空间 DPAPI 加密持久化于 `secrets.vault`，不混入常规 SMTP 发件人列表与发件队列。
- **双连接 IMAP 同步、安全阅读与 FTS5 全文搜索**：每个账户运行 `workConn + idleConn`（24 分钟保活 `IDLE` + 指数退避重连），支持 Special-Use 映射、GBK/GB18030/Big5/ISO-2022-JP/EUC-KR 解码、3 级会话归并、`bluemonday` HTML 净化与外链追踪图拦截、Shadow DOM 样式隔离阅读、按需附件下载与 LRU 回收、以及 FTS5 `trigram` + 1~2 字中文短词降级检索。
- **身份锁定写信与持久化发件状态机**：回复/转发默认锁定原收件账户（后端 `ERR_IDENTITY_LOCKED` 二次防误发校验），2s 自动保存草稿。SMTP 的 BCC 仅走信封，Graph 仅在提交给微软时写入出站 MIME 的密送头；`outbox_jobs` 统一承载零网络真撤回、跨重启定时发送、断网退避重发与智能 `\Sent` 去重。
- **通讯录、自动化规则、日程与 BYOK AI 隐私网关**：自动往来联系人提取/去重合并/vCard 导入导出、发件人与子域名黑名单拦截、带 30 天干跑预览的优先级规则引擎、RFC3834 防死循环休假自动回复、`.ics` 本地冲突检测与 `METHOD:REPLY` 一键 RSVP、遵循 DMARC 对齐原则的 SPF/DKIM/DMARC 启发式钓鱼预警与三段式分色安全横幅、脱敏诊断包导出、以及受 5 步 `PrivacyGuard` 保护的多模型（OpenAI/DeepSeek/Claude/Gemini/本地 Ollama/自定义兼容网关）SSE 流式 AI 助手。
- **阅读摘要与按需拟稿**：摘要和回复草稿独立生成并在本地缓存。可选择在右侧 AI 面板展开时自动摘要新打开的邮件，默认关闭；敏感邮件始终拦截，回复草稿从不自动生成，也不会代替用户发送。
- **邮件保真翻译**：用户可用内置免费引擎或 BYOK 模型手动翻译。阅读器按段显示进度，保留原有排版，翻译中可切换原文、仅译文或双语。每批译文保存在当前空间；停止或失败后可跨重启续翻，完整命中不再请求引擎，也可手动重新翻译。
- **内置本地 HTTP MCP 服务与 Agent 授权闭环**：零外部 CLI（取代 `himalaya`），桌面端内置仅绑定 `127.0.0.1` 回环地址的 Streamable HTTP MCP Server，支持为 Claude Code、Codex、Cursor、OpenClaw 等本机 Agent 签发空间绑定的独立密钥（仅存 `SHA-256` 哈希）、限制可用邮箱账号与四档最小权限（只读元数据、读取净化纯文本正文、读写草稿、发信动作），复用本地 FTS5 检索、敏感邮件分级守卫（高危硬拦截、验证码软拦截默认打码为 `[REDACTED_CODE]`）与持久化发件队列，提供唤起桌面写信窗及禁发 / 10 分钟桌面审批卡 / 受控直发（每小时配额 + 不少于 10 秒撤销窗口 + 系统通知提醒）三态发信闭环。
- **桌面端深度集成、中英双语、交互动效与三端分发**：全站零依赖强类型中英双语（`zh-CN` / `en-US`）即时切换与持久化、去原生化自定义控件库（含 ESLint 与单测门禁）、列表与正文阅读区统一回到顶部轻胶囊、冷启动棱镜开屏、可打断 GPU 反向亮暗主题过渡、0 邮箱冷启动四区空态引导、异步闭环画勾（`AsyncActionButton`）与四步实时握手步进条（`HandshakeSteps`）、单实例锁（`mailto:` / `.eml` / `.ics` 唤起）、窗口几何状态记忆、带本地空间切换子菜单的系统托盘、开机自启与 `--silent-tray` 静默驻留、Windows / macOS / Linux 原生隐私桌面通知、双通道（Stable / Beta）GitHub Releases 自动检测与 SHA-256 强校验升级闭环（Windows NSIS 静默覆盖、macOS DMG 与 Linux DEB 打开安装），以及 Windows `.exe` / macOS Universal `.dmg` / Linux 双架构 `.deb` 构建链路。
