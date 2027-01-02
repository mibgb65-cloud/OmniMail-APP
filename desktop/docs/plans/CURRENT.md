# 当前状态

- **收发性能**。IMAP 收件箱首批入库即刷新，实时同步可使用保留槽位。发件箱最多并行三个账户，SMTP 大附件流式入库和上传，IMAP 大附件按分段解码落盘。[架构与边界](../architecture/OVERVIEW.md#收发与后台调度) · [本地基准](../development/TESTING.md#收发性能)

- **工作空间升级**。联系人分组和别名修复使用 v37、v38。问答归档和 Omni 运行记录使用 v42、v43，按表依赖先于 v39 提案表初始化。使用过本地预览版和上游版的工作空间会按表结构补齐迁移，保留已有问答、审批与自动化记录。[架构概览](../architecture/OVERVIEW.md)

- **本机邮件迁移**。欢迎页与设置共用自动探测、按账户分配和后台批量导入。已覆盖 Outlook PST / OST、Thunderbird、Apple Mail、Foxmail、网易邮箱大师、Windows Live Mail、Evolution 和 Maildir 的可读本地格式。Foxmail 7.2 支持在本机解密读取加密缓存中的正文、附件和内嵌图片，本机副本不可用时从同地址 IMAP 邮箱自动补齐，兼容已导入的文字副本。地址未匹配时自动建立或复用本地归档。POP 与 IMAP 邮件按常用目录及原有子目录整理，支持管理本机文件夹和邮件。可按邮箱或自定义文件夹同步到 IMAP，支持保留原目录、选择已有文件夹或指定位置新建文件夹。[使用说明与兼容范围](../product/OUTLOOK_PST.md)

- **整理与跟进**。IMAP 收发归类支持预览和分方向开关。写信支持正文多图统一缩放，待回复邮件可按天提醒。历史邮件通过 51 GiB 合成附件落盘与独立的 20 万封查询测试。[使用说明](../product/INBOX_FOLDERS.md#按文件夹名称智能归类) · [基准测试](../development/TESTING.md#历史邮件与日常操作)

- **Omni AI 内置智能体**。前后台使用 Eino ADK 调度。侧栏按模型列表返回的档位和默认值提供思考强度选择，等待时显示当前工具、已读资料数和用时。模型旁可选「手动确认」或「全自动」，每次提交固定模式和选中资料。普通会话共用内置工作空间工具，支持邮箱检索、文件、联系人、日程、草稿、受控发件与撤销、业务设置和自动化提案。输入框可上传本地文档和图片作为资料，图片按模型协议多模态发送；回形针旁提供独立图片上传按钮，已选图片显示缩略图并可点击打开全屏灯箱，本地图片或文件也可直接拖入输入框，发送后的用户消息气泡保留图片缩略图/灯箱与文件标签；设置页提供默认开启的命令行高级权限（旧工作空间首次加载迁移为开启，可手动关闭），前台会话与后台自动化都可逐次确认执行本机命令，系统提示与工具声明预先说明平台 shell、UTF-8、非交互、`cwd`、超时和 32 KiB 输出限制，后台等待确认时在运行记录显示等待并通知，快捷技能和只读续接不可使用。Codex、Claude、CodeBuddy / WorkBuddy 和 Antigravity 输入框使用同一上传入口、图片预览与拖放交互及限制，文档提取为文字、图片按各自协议发送，发送后的消息同样展示上传附件；同一高级权限开关控制其本机命令并逐条确认，后台自动化仅放行逐条命令审批。前台超时可从检查点继续；会话记忆跨选中邮件和确认模式延续，后续提问自动承接最近任务、编号映射与检索范围。单封追问优先关联最近确认的原信，多封候选由本地确认卡澄清。关键词搜索支持按任务动态扩展多语言关键词、已同步历史和分页。邮箱浏览支持最早优先、按字段批量查词和跨邮箱主题清单。已查完的条件提供覆盖说明，重复搜索和查看可复用已有结果。参数失败回传当前工具声明，侧栏显示原因，连续无效时停止空转。侧栏和协作窗支持流式回复、引用核对和会话记忆。[会话与确认](../decisions/ADR-009-omni-agent.md) · [Eino ADK](../decisions/ADR-010-omni-eino-adk.md) · [执行模式](../decisions/ADR-011-omni-approval-modes.md) · [命令行智能体](../decisions/ADR-004-multi-agent-copilot-mcp.md)

- **收件规则与自动化**。8 类 70 个事件共用组合条件，支持收件规则实际命中、执行前复核、发送前检查、筛选视图、手动批量、本地操作及独立智能体会话。侧栏支持创建、编辑、确认、试跑、启停和归档通用任务。按任务配置引擎、模型及读写授权。对话记录按任务分组展示运行和回执，可追问和重跑。外部客户端可分别授权提交提案和运行指定任务。[设置与事件目录](../product/AUTOMATION.md)

- **收件箱文件夹**。侧栏和收件箱右键菜单可管理 IMAP 云端文件夹，邮件支持跨目录拖放和按发件人建规则。已有邮件可从「设置 → 收件规则」预览并确认归类。见[收件箱文件夹和自动归类](../product/INBOX_FOLDERS.md)。

- **通讯录**。写信时可从本机联系人、分组和发件邮箱的 263 企业通讯录选择收件人、抄送和密送。263 企业通讯录通过邮箱账号协议自动同步，支持定时与手动刷新，失败保留上次名单并复核拦截状态。可通过同一 IMAP 邮箱跨电脑自动双向同步联系人和分组，支持离线重试、手动加密备份和按版本合并恢复。详见[操作说明](../development/ENTERPRISE_DIRECTORY.md)。

- **智能体资料协作**。输入 `@` 或使用「添加到会话」选择多个窗口和资料，自动模式在提交时固定当前对象。智能体可直接读取附件，也可在处理邮件时引用[资料库](../development/LOCAL_INTEGRATIONS.md#复用资料库中的文件)中的内容。知识库通过外部服务接入。桌面协作窗独立置顶，支持展开预览、查看结果和定位原信。助手和资料引用可直接打开当前页之外的原信，助手按阅读区确认反馈跳转结果。对话内的操作记录默认收起，待审批时自动展开。详见[本地集成](../development/LOCAL_INTEGRATIONS.md#选择资料与查看进度)。

- **工作空间与导航**。点击左下角工作空间进入设置，或按 `Ctrl+,` / `Cmd+,`。左上角开关控制侧栏，窄窗口使用导航抽屉，macOS 普通窗口为系统按钮留出空间。

- **设置导航**。设置按应用与账户、邮件处理、智能与集成、安全与数据分组。侧栏底部显示版本与关于入口。AI 助手和 MCP 与 API 支持按关键词直达分区、键盘切换并保留分区间的输入。「MCP 与 API」按外部客户端、快速接入、内置智能体、本地服务和调用记录分区。可核对每把密钥的实际接口、发信和验证码策略，按用途搜索接口，比较侧栏与后台自动化的授权范围。可分别创建 MCP 或只读 HTTP API 密钥并复制对应地址。

- **Codex 与 MCP 快速接入**。顶栏显示当前智能体的图标和名称。侧栏展示连接与恢复进度，输入框上方的「MCP」可检索邮件工具和 Codex 返回的其他服务。Codex 模型与 provider 沿用 CLI 配置，API Key 和 Magpie 等 Responses 中转无需 OpenAI 账号登录。侧栏支持原生技能、计划与用量、回合补充、追问和任务队列。会话工具支持分支、压缩、归档、恢复和分页查看 Codex 原始对话。在「AI 助手 → 智能体」可按需查询 Codex 账号额度。快速接入支持多邮箱授权、常用权限预选和实时接口预览。外部接入支持 Codex 本地插件、Claude Code 用户级导入和通用 stdio 配置，详见[接入步骤](../development/LOCAL_INTEGRATIONS.md)。

- **读信 AI 与智能体**。正文工具条支持摘要、可选方向的拟回复、分析、翻译和日程。阅读器和设置页均可选择默认翻译服务，包括内置免费翻译、Google、MyMemory、自建 LibreTranslate 和当前 AI 模型。长邮件并行翻译，按序更新进度并支持断点续翻。`Alt+A` 切换单封问答浮窗，可翻阅历史、预览记忆和清空本封问答。Omni AI 自动总结长对话，按语义查找历史原文和长消息中的细节，可查看上次引用的片段、用户决定、要求与待确认事项的来源和更新轮次。首次配置采用欢迎、邮箱接入、本机邮件导入和 AI 渠道四步，提供本地网关和常见模型服务预设。在「AI 助手 → 模型与密钥」配置服务、密钥、模型和自动摘要。「偏好与记忆」「共享与隐私」按工作空间保存设置。`Ctrl+J` / `Cmd+J` 切换智能体侧栏。

- **桌面通用设置与日历待办**：通过工作空间菜单进入通用设置，统一调整语言、主题和圆角。工作空间入口显示名称首字和浅色圆形底纹。切换前保存原空间的修改。主题动画和异步设置响应绑定发起空间。侧栏默认在归档下方显示垃圾邮件与回收站，可改回底部。日历与待办成组显示，复用日程和完成状态；已完成普通及重复日程不再提醒，恢复后按规则提醒，同 UID 跨邮箱按账户与 UID 定位。对话支持成员头像和图片缩略图，悬停显示原图，点击在深色遮罩上直接预览原图，支持方向键切图和失败重试。联系人及分组成员大列表按可视窗口渲染。


- **Windows 11 一体式顶栏适配、侧栏折叠调宽、列表样式开关与 AI 侧栏 GFM 表格解析（#107）**：Windows 主窗口保留无边框一体式顶栏并启用 Wails v3 原生非客户区支持（`NonClientRegionSupport`，启动时检测到触摸屏则由 WebView2 子窗口接收触摸，其余设备开启合成托管），顶栏与工作区画布融为一体并补齐 46px 贴边三键热区、`--wails-non-client-region`（支持 Win11 Snap Layouts 与右键系统菜单）、最大化/还原双图标、红底关闭悬停与失焦柔化；左侧导航栏支持手动折叠为窄图标栏（按钮与 `Ctrl+B` / `Cmd+B`）及右缘无障碍拖拽调宽（`180~320px`，双击复位并联动右侧 AI 面板）；「设置 → 收件箱与阅读」新增「邮件列表样式（卡片 / 分隔线）」开关并按空间持久化；顶栏常态同步状态收拢为轻量圆点图标 + Tooltip，精简多工作空间与设置页中裸露底层实现术语的冗余文案；同时为 AI / 智能体侧栏 Markdown 渲染接入 `remark-gfm`，支持表格（带横向滚动容器）、删除线与任务列表解析。

- **触摸与鼠标协同**。同一个工作台支持手指点按、滚动及鼠标悬停、右键。触屏设备可点邮件时间旁的「更多」选择批量操作，点对话气泡显示快捷操作。读写工具栏利用按钮间隙增加可点区域，列表根据可用宽度收纳摘要标识和批量命令。

- **桌面端写信富文本编辑器升级（#104）**：依据 [ADR-005](../decisions/ADR-005-compose-tiptap-rich-editor.md) 将桌面端写信正文编辑器由手写 `contentEditable`/`execCommand` 升级为 Headless TipTap v3（ProseMirror），新增白名单内联样式清洗（`composeStyleSanitizer.ts`，严格放行 `text-align`/`color`/`background-color`/`font-size`/`font-family`/安全图片宽度并继续拦截脚本与外链 CSS），完整补齐撤销/重做、正文与 H1–H3 标题层级、字号、文字颜色与背景高亮色板、左/中/右/两端对齐、无序/有序列表、引用块、行内代码与代码块、分隔线、清除格式、已有超链接原地编辑/移除，以及本地 `/omnimail-cid/` 内嵌图 25%/50%/75%/100% 快捷缩放与删除，全面兼容自动保存、撤回重编、AI 行内助写只读锁、剪贴板粘贴与 `multipart/related` MIME 发信闭环。

- **对话收件箱文字优先极简流与下挂小附件卡重构（#68）**：同步更新 `OmniMail-redesign.fig` 画板 `33 · 联系人对话视图与聊天闭环规范`（浅/深双模主工作台与规范卡）并完成桌面端前后端落地：`chatview.ListConversations` 默认按时间混排全量会话并支持 `all / people / automated` 降噪筛选，左侧列表移除常驻分类页签、`最近联系` 组头与底部收纳条，瘦身为「头像 + 名称/时间 + 单行纯文本（去信 `↑ ` 前缀）+ 蓝/灰双色未读胶囊」双行卡片与顶栏轻量筛选浮层；右侧会话流默认收起往来档案抽屉、关闭默认 `PreferRichHTML` 首屏富排版（纯海报邮件自动给出原件兜底入口）、移除话题分栏与全宽分割线，仅在话题起始或变更气泡内首行轻量展示邮件主题，将引用回复/翻译/展开引用/图文原文/查看原邮件收纳至侧边悬浮 `ChatBubbleHoverBar`，并将普通附件与正文 `>= 8KB` 内联截图（过滤 `< 8KB` 签名装饰小图）显示在消息下方，已缓存图片使用直接可点的缩略图，普通文件使用附件卡，时间与发送人放在同一行。

- **macOS `mailto:` 原生协议唤起与跨端原子写信预填优化（#77）**：在 `platform_darwin.go` 补齐 `ApplicationLaunchedWithUrl`（`kAEGetURL`）与 `ApplicationOpenedWithFile` 监听并完善 `Info.plist.tmpl` 的 `mailto` / `omnimail` Scheme 声明，放宽 `mailto:` 可信长度上限至 `8192` 字节并收敛至单一 `omnimail:desktop:intent` 广播防重复建草稿；`outbox.CreateDraft` 与前端 `openPrefilledCompose` 升级为一次性原子预填 `To`/`Cc`/`Bcc`/`Subject`/`Body`（兼容 RFC 6068 编码边界、切换前自动落库未保存草稿、PIN 锁屏解锁续接与 0 邮箱引导）。

- **多智能体统一接入、MCP 可视化 UI 遥控与邮件技能闭环（#66）**：已完成 SQLite v20 `agent_sessions` / `agent_turns` 迁移、按空间持久化的 `agentActiveEngine` / `agentCredentialMode` / `agentKnowledgeDir`（严格拒绝驱动器根与敏感目录）、`mcpserver` 会话级内存临时令牌 `IssueInternalAgentLease`（外置未开启时按需 `127.0.0.1:0` 内部监听、OTP 物理硬隔离、100% 人工发信审批门禁）与 6 个界面遥控及日历工具（`get_workspace_context`、`ui_navigate`、`ui_open_compose_prefill`、`ui_highlight_messages`、`list_calendar_events`、`upsert_calendar_event`）、`internal/agentharness` 四引擎沙箱驱动（`CodeBuddyDriver`、`CodexDriver`、`AntigravityDriver`、`ClaudeDriver` + JobObject / 进程组与只读工作目录锁定）、以及跨全工作区常驻的「智能体协同中枢」侧栏（`Ctrl+J` / `Cmd+J`、打开首选智能体、思考折叠、实时工具轨迹卡、4 个内置 `/` 邮件技能与中断按钮）、收件箱聚焦高亮横幅和「设置 → AI 助手」四引擎配置卡片，详见 [ADR-004](../decisions/ADR-004-multi-agent-copilot-mcp.md)。

- **Linux 多格式双架构分发与更新适配（#69）**：Linux 打包链路扩展为单次编译同步产出 `amd64` / `arm64` 双架构 `.deb`、Arch Linux `.pkg.tar.zst`（nFPM `archlinux` + `vercmp` 预发布版本映射）与轻量宿主机 WebKit Type 2 `.AppImage`（锁定 SHA-256 的 `type2-runtime` + `mksquashfs -comp zstd` + `AppRun` 依赖预检提示），见 [ADR-003](../decisions/ADR-003-linux-package-formats.md)；应用内更新器与前端升级引导同步识别 `$APPIMAGE`、Arch `pacman` 与 Debian `dpkg` 运行形态，按实际格式执行 `SHA256SUMS.txt` 强校验、自动赋权与差异化升级指引。

- **带 `Content-ID` 空正文邮件修复与 Windows 通知提权隔离治理**：修复 MIME 正文段携带 `Content-ID`（阿里云、Mailjet 等常见）时被误归为内联附件导致正文空白的问题，并将 `mailrepair` 升级至 v7 自动从本地 `.eml.zst` 恢复存量空正文、摘要与 FTS 索引；修复 NSIS 安装完成页提权启动导致 `OmniMail.exe` 运行在管理员态并与 Windows 通知中心 COM 完整性级别隔离的问题（统一经 `explorer.exe` 降权启动），补齐进程 AUMID 绑定、`ChangeWindowMessageFilterEx(WM_COPYDATA)` 跨完整性级别放行与 `--toast-com-activator` 轻量 COM 中继，确保普通态与提权态点击右下角通知均可稳定唤醒并跳转对应邮件。

- **外链图片转发兼容与 Windows 通知 COM 激活跳转**：受控外链图片网关升级为标准浏览器请求头、直连多 IP 优先 IPv4 回退拨号、二进制魔数嗅探（兼容 `octet-stream` 下 AVIF/PNG/WebP 等）、严格静态 SVG XML 审计放行（`sandbox` CSP 隔离并阻断脚本/外链/XXE）、修复双重实体反转义与含空格/圆括号图片 URL；Windows 桌面通知新增纯 Go COM `CustomActivator`（`IClassFactory` + `INotificationActivationCallback` + `LocalServer32`），点击右下角通知可直接进程内拉起置前主窗口并跳转至对应邮件（未运行时冷启动直达），并兼容 `omnimail://` 尾斜杠与安装/卸载注册表清理。

- **账户专用代理与外链图片受控转发（#64）**：常规邮箱账户支持独立配置「跟随工作空间 / 专用代理（HTTP、HTTPS、SOCKS5，含加密账密鉴权）/ 强制直连」三态路由（SQLite v18 + `secrets.vault`）；专用代理不可达时严格阻断直连并在 OAuth 唤起浏览器前预检拦截，邮件与对话阅读器的外链图片及 CSS 背景图统一经 `/omnimail-remote-image/` 按所属账户代理策略受控转发。

- **本地 MCP / HTTP API 授权（#56）**：新增按入口、空间、邮箱和操作签发的独立密钥；HTTP API v1 只读，不开放远程连接。见[本地集成与 HTTP API](../development/LOCAL_INTEGRATIONS.md)。

- **多端文档下沉与按年月日三级任务归档**：原根目录 `docs/` 已完整下沉至 `desktop/docs/`（140 份历史任务全部重排至 `desktop/docs/tasks/completed/YYYY/MM/DD/` 三级目录），同步初始化 [`android/docs/`](../../../android/docs/README.md) 与 [`ios/docs/`](../../../ios/docs/README.md) 独立文档体系，并对齐根 `AGENTS.md`、`README.md`、CI 纯文档快通道与 Release 发版说明路径。

- **多账户侧栏体验与对话视图性能治理（#51）**：已完成深色模式「写邮件」沉稳品牌蓝令牌（`#1d4ed8`）与键盘焦点环修复、侧栏「邮箱账户（N）」按空间折叠记忆与单账户筛选复位胶囊、`<= 1024px` 窄抽屉与宽侧栏共用待发/定时入口、SQLite v15 `idx_msg_labels_label` 反向索引与 `GetScopedCounts` 全范围标签计数（零后台 `MailDelta` 负担、三态乐观更新与乱序保护）、以及 SQLite v16 `message_chat_digest` 窄边表 + 三覆盖索引、`chatview` 零溢出页窄列列表、会话详情游标分页 + `GetChatBubbleHTML` 单封按需富文本（随外链拦截设置即时失效且带活跃保护的 150 条有界淘汰）、`useChatViewData` 后台重查风暴消除、对话模式下普通列表查询挂起与空轮询 `MailDelta` 抑制，并通过 30 账户 10,000 封磁盘基准实测。

- **Go 1.27.4 基线升级与 Linux 桌面端支持（#47）**：已完成 Go 工具链与模块基线升级至 `Go 1.27.4`（含 CI/Release 全绿门禁），并新增纯 Go 零 CGO（`purego`）Linux 桌面端支持：接入 Freedesktop Secret Service（`org.freedesktop.secrets` / `secret-tool`）凭据盒主密钥保护、D-Bus `org.freedesktop.Notifications` 原生通知与点击唤醒、真实 `Statfs` 卷余量与系统外观监听、GTK 原生窗口框架与按需 GPU 加速、应用内 `.deb` 更新检测与 SHA-256 强校验，以及 `amd64`/`arm64` 双架构 `.deb` 打包脚本与 GitHub Actions 三平台统一发版流水线。

- **全量历史邮件同步与对话联系人定向补齐（#48）**：已完成 SQLite v14 `full_sync_jobs` 断点续拉表、离线历史窗口 `0（全部历史）| 30 | 90 | 180 | 365` 前后端联动、最多 2 账号并行的后台低优先级 IMAP/JMAP 全量调度器（含 512MB 磁盘余量熔断、静默入库与 `omnimail:sync:full-progress` 实时进度）、按联系人与别名精准回溯远端往来且不破坏 `oldest_uid` 游标的 `BackfillChatContactHistory`、以及设置页/账号详情/顶栏同步浮层/对话流顶部完整度提示横幅四处双语交互。

- **联系人对话视图与聊天闭环（#17）**：已完成 SQLite v13 `message_participants` 物化索引、确定性历史引用/签名剥离、`internal/chatview` 多邮箱联系人归并与群聊/通知分流服务、以及四栏沉浸式对话前端（含 VIP 常驻环、方向气泡、按需原邮件 HTML 展开、AI 待回复勾选带入与胶囊回复框）。

- **邮件验证码提取（#20）**：SQLite v12、本地规则及可选 Clairic 已实现；包含实时事件、原生通知分流和快捷复制。真实 Workers AI、原生系统通知与高保真画板的逐屏对照待人工验收。

- **工程与架构基线**：Wails v3.1.0 + Go 1.27.4（纯 Go 零 CGO）+ React 19 + TypeScript 5.9 桌面工作台，共注册 14 个 Wails v3 Service（208 个强类型 RPC 方法）与实时事件通道；手写源码文件限制为 `<= 200` 行。
- **Fastmail / 通用 JMAP**：在 MCP v8/v9 后新增 SQLite v10 迁移。JMAP 邮箱支持实时推送及轮询降级、历史回填、附件和发信，仍待真实服务商联调及设计稿逐屏对照。
- **业务与协议闭环**：已完成 Phase 1~Phase 4 全量后端与前后端真实联调能力（无登录本地多空间与 Argon2id PIN 锁、SQLite WAL 21 表与 v9 迁移（含未读索引、账号 SMTP / Graph / 仅收件发件模式及本地 MCP 密钥/实测客户端身份/发信审批/审计表）及 Zstd CAS 存储、加密凭据库 `secrets.vault`、内置本地 `127.0.0.1` Streamable HTTP MCP Server（14 个 V1 工具、Host/Origin 防 DNS Rebinding 守卫、空间 PIN 锁屏熔断、敏感邮件分级守卫及发信三态审批/受控直发闭环）、16 家服务商预设（含腾讯/阿里/网易/飞书/263/Zoho 6 家企业邮箱与 DNS MX 自动识别）与 PKCE OAuth2（含 Gmail 及 Outlook / Microsoft 365 公开客户端 PKCE S256 `localhost` 回调、双节点 SMTP 探测与 Microsoft Graph `Mail.Send` 发件回退及仅收件降级、令牌轮换与重授权恢复）/ 授权码测连、腾讯 WorkBuddy Agent 邮箱浏览器授权与原生 REST 接入、沉浸暗色独立隔离 WebView2 官方网页登录（含 `1.5s` 自动会话感知与验证关窗闭环）与 Go 原生只读 Meta Muse Mail `@muse.ai` 会话接入（`http/1.1` ALPN 严格匹配 + 系统代理 `CONNECT`/`SOCKS5` 隧道 + 阶段脱敏诊断）、双连接 IMAP 增量/IDLE 同步与 QQ 邮箱容错重连/历史回溯、首次接入与历史回填静默门控、IMAP 连续 UID 区间合并写回与全量未读标志对账、作用域级「全部标为已读」与 6s 互抵撤销闭环、Windows 系统通知 `1.8s` 定长窗口突发聚合与按范围即时清空、CJK/裸 GB18030 邮件头容错解码、安全白名单 CSS `<style>`/`class` 净化（含系统 `prefers-color-scheme` 作用域改写、MSO 条件注释剥离及远程背景图默认拦截 + 放行可逆还原）与本地存量邮件 `.eml.zst` 按需平滑修复、Gmail `All Mail` 会话重复记录稳定去重、FTS5 全文检索、写信富文本与剪贴板内嵌图 `multipart/related` MIME 组装、写信身份锁定与 `outbox_jobs` 零网络真撤回/跨重启定时/退避重发队列、通讯录/黑名单/规则干跑/防循环休假回复/`.ics` 冲突与 RSVP、5 步 `PrivacyGuard` 多模型 SSE 网关（含敏感邮件精准分级守卫与单封手动脱敏放行）、空间级持久化邮件保真翻译检查点与跨重启续翻（含活跃进展看门狗、二分拆批与单条纯文本兜底、超长段透明切分回拼、毒丸单条隔离跳过与有界并发动态 429 降级调度）、SPF/DKIM/DMARC 钓鱼检测与脱敏诊断包导出），并通过 7 家真实邮局只读连通实测与单封自发自收闭环验证（详见 [BACKEND_IMPLEMENTATION_REPORT.md](../BACKEND_IMPLEMENTATION_REPORT.md)）。
- **交互动效、双语国际化与生产发版体系**：已完成全站强类型中英双语（`zh-CN` / `en-US`）国际化与英文排版防溢出、全仓去原生控件门禁（`CustomSelect` / `Checkbox`）与全站邮箱账户下拉收起态内联真实邮箱地址副标题规范（`showSublabelInTrigger`）、全局 `FadeScroll` 自定义悬浮滚动条与回到顶部轻胶囊、列表无缝分页与骨架屏入场、外链安全确认弹窗与白名单、暗黑模式 HTML 双模式（深色适配/原始白底）与纯文本链接识别、内嵌 `cid:` 图全兼容与图片悬停预览和应用内灯箱（缩放、旋转、切图、复制与保存）、写信富文本工具栏与弹窗级拖拽附件、写信内联 AI 的写作要求、快捷操作与草稿预览（生成时锁定输入和发送，支持停止并保留片段、替换正文或追加到末尾）、快速回复发件身份锁定胶囊三级自适应渐进降级与完整身份 `Tooltip`、零通栏推挤的 `TopBarSyncChip` + `SyncStatusPopover` 轻量同步状态浮层与侧边栏单账号原位异常标注（含 IMAP 建连瞬时断连 2 次静默短退避重试与自动恢复归绿）、侧边栏邮箱账户精简显示与双入口快捷重命名闭环（`AccountRenamePopover` + 设置页账户显示名称）、轻量化标签贴标与原地管理闭环（`LabelPickerPopover` 锚定浮层/右键级联子菜单/`L` 快捷键三态即点即贴与一键新建贴标 + 阅读器主题微胶囊 `×` 直删 + `LabelEditPopover` 侧边栏原地新建/改名/换色/删除）、DMARC 对齐与三段式分色安全警示横幅、macOS 与 Windows 原生外壳与系统状态集成（macOS 原生红绿灯标题栏与不透明页面、双端系统浅/深色外观自适应品牌图标、macOS Dock 精确未读数角标与 Windows 任务栏 `99+` 覆盖角标及托盘未读红点、PIN 锁屏即时清零保护、主视图切换交叉淡入动效）、冷启动棱镜开屏动画、精简首次启动欢迎首屏与 NSIS 安装偏好透传、单会话 GPU 可中断反向亮暗色主题过渡、0 邮箱冷启动四区空态引导、统一 `980×760` 零跳动双栏邮箱选型（`AddAccountModal`，含 AI Agent / 个人与常规 / 企业邮箱三分类筛选与即时搜索，且全站 17 家内置服务商统一采用高清透明官方品牌图标）与双栏高保真接入指引（`ProviderGuideModal` / `OAuthFlowModal` / `ManualImapModal` / `WorkBuddyConnectModal` / `MuseConnectModal`）、右下角非阻塞悬浮连接与首次同步进度卡（`ConnectSyncDock`，全量纳管授权码、手动 IMAP、OAuth 回调自动收起及 WorkBuddy / Muse 后台绑定与首屏拉取，支持失败点击恢复表单或 OAuth 四步协议诊断直达外链及凭据内存即时清零）、「设置 → MCP 与 API」的外部客户端、快速接入、内置智能体、本地服务和调用记录（`McpSettingsTab` / `McpKeyModal` 三选一授权模式、折叠高级安全选项与五合一客户端接入片段复制）与右下角 Agent 发信审批悬浮卡（`McpSendApprovalDock`，支持 10 分钟倒计时、多条翻页与一键批准/在写信窗编辑/拒绝）与统一三栏浮层卡片对齐的 `WorkBuddyMailView` / `MuseMailView` 智能体邮箱工作台、`AsyncActionButton` 异步加载闭环画勾与 `HandshakeSteps` 四步实时握手步进条、四档响应式顶栏更新胶囊与悬浮卡（`TopBarUpdateChip` / `TopBarUpdatePopover`）及重构后的三卡片「设置 → 关于」与连接真实仓库 `mibgb65-cloud/OmniMail-APP` 的后台 SHA-256 强校验 NSIS 静默覆盖自动重启更新闭环，以及支持三轨版本号（`prod → vX.Y.Z`、`test → vX.Y.Z-beta.N`、`dev → vX.Y.Z-alpha.N` 本地打包）、双平台统一安装包命名（`OmniMail-windows-Setup-vX.Y.Z[.beta.N|.alpha.N].exe` 与 `OmniMail-macos-universal-vX.Y.Z[.beta.N|.alpha.N].dmg`）、`feat/* → dev → test → prod` 三级 PR 门禁晋级与标签显式触发（含所属受保护分支祖先校验）的 GitHub Actions 自动发版流水线（本地构建按版本隔离输出至 `dist/release/<Version>/`）。

- **下一步**：持续跟进真实多账号高频日常使用下的 IMAP 边缘兼容性与交互细节反馈，按节奏迭代 Beta 测试包并准备首个正式开源 Stable Release。
