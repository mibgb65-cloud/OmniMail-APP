# Android 端产品范围

OmniMail Android 端延续「开源、无云端登录、本地优先（Local-First）」核心理念，基于 `OmniMail-Mobile.fig` 高保真设计稿在移动设备上提供多邮箱统一收发、隐私可控 AI 与多空间物理隔离体验（桌面端基线参见 [`desktop/docs/product/PRD.md`](../../../desktop/docs/product/PRD.md)）。

## 当前已实现验收范围

- **跨端同源 Design System、空间转场与 120Hz/LTPO 引擎（画板 `00` ~ `01`）**：44 项 W3C DTCG 浅/深双模语义令牌、三层空间材质（Level 0 冷灰蓝呼吸底板 / Level 1 `22.dp` 悬浮主白板 / Level 2 `54.dp` 悬浮胶囊导航坞 + 弹簧滑块 + 写信主按钮）、`OmniMotion` 共享轴视差路由转场与栈级滚动保持、90/120/144Hz 同分辨率峰值解锁与 LTPO 静止降频自适应调度、Edge-to-Edge 状态栏与手势导航栏沉浸避让、`< 600.dp` 手机单栏与 `>= 600.dp` 折叠屏/平板三栏自适应主从视图，以及私密工作空间生物识别安全锁。
- **零云端首次启动、11 大邮箱服务商预设与 OAuth2 PKCE 接入（画板 `02`）**：4 步接入向导（零云端承诺 → Gmail / Outlook / QQ / 网易 163 / iCloud / Yahoo / Yandex / Naver / Linux.do / Fastmail JMAP / 企业 IMAP 共 11 大预设智能填充与邮箱域名自动识别切换 → IMAP/JMAP 智能配置与 Chrome Custom Tabs OAuth2 PKCE S256 免密授权 → DNS/TLS/入站 `EXAMINE INBOX`/出站 4 阶段实时握手诊断，支持离线沙盒核验、一键清空内置演示数据及接入后非阻塞后台增量拉信）。
- **多空间统一收件箱与手势效率流（画板 `03` & `09`）**：物理隔离工作空间切换与新建、多邮箱彩色品牌胶囊筛选、全部/未读/星标/附件分段过滤、左滑稍后处理/右滑归档与底部撤销条、长按批量多选操作栏、动态验证码一键复制胶囊、局部账号异常修复浮层、离线 Local-First 模式横幅与 Inbox Zero 清零空态。
- **安全会话阅读器、零脚本富排版沙盒、双语翻译与会议 RSVP（画板 `04`）**：真实邮件头 SPF/DKIM/DMARC 与显示名仿冒钓鱼预警横幅、`HtmlMailSandboxSanitizer` 零脚本富文本 HTML 安全沙盒 `WebView`（内联 `cid:` 图片转 Data URI、默认拦截远程追踪像素并支持单封按需放行、「富排版 / 纯文本」一键切换）、端侧 AI 要点提炼与快捷回复芯片、原文/双语对照翻译切换、`.ics` 会议邀请自动解析与参会回执、IMAP 远端附件按需流式下载 + AES-256-GCM 密封缓存 + 图文沙箱预览 + `FileProvider` 系统打开/分享与 SAF 另存，以及底部身份锁定内联回复栏。
- **身份锁定写信、自定义邮件签名、真实加密附件流与多通道 Outbox（画板 `05` & `10.03`）**：支持回复原收件账号锁定、可编辑写信小尾巴签名自动带入、系统 `OpenMultipleDocuments` 文件选择器真实附件挂载（15 MB 上限 + AES-256-GCM 密封缓存 + RFC 5322 `multipart/mixed` 编码）、AI 语气精简、定时排程、正文提「附件」未挂文件防呆弹窗、系统 `ACTION_SEND` / `mailto:` 外部直达写信，以及支持秒级可撤回倒计时、通用 SMTP 465→587 STARTTLS 与 PLAIN→LOGIN 容灾回退、OAuth2 HTTPS 发信回退（Gmail REST / Microsoft Graph）与已发送本地归档的 Outbox 队列。
- **文件夹中枢、#标签盲索引检索与生产力闭环（画板 `06` & `11` ~ `14`）**：
  - 语义化系统文件夹计数（同步 `OUTBOX`/`DRAFTS` 真实队列数）、自定义 `#标签` 快捷芯片与基于 HMAC-SHA256 词元的 SQLite FTS4 离线毫秒级检索、多维组合筛选浮层、本地附件中心；
  - **People Chat 对话收件箱**：跨邮箱同人归并、自动识别 `noreply` / 通知订阅收纳与多人讨论、中英文历史引用自动剥离、打开会话自动消未读、沉浸聊天气泡流与往来档案抽屉；
  - **通讯录与 VIP**：VIP 关注、黑名单拦截与 `+alias` 重复联系人检测合并；
  - **日历日程与自动化**：日程议程时间轴、从邮件提取日程入历、本地自动化规则开关、RFC3834 防循环休假自动回复、订阅收纳匣与智能体邮箱状态监控。
- **Omni AI 隐私工作台、系统通知、桌面小组件与全量设置中心（画板 `07`、`08`、`10`）**：5 步 `PrivacyGuard` 实时安全审计（私钥/钓鱼硬拦截、验证码 `[REDACTED_CODE]` 打码）、跨邮箱本地溯源问答、多轮语气拟稿，`WorkManager` 系统级周期后台增量同步（15/30/60 分钟与仅手动切换）、Android `4×2` 桌面主屏收件箱小组件（`OmniMailInboxWidgetProvider`，支持一键固定主屏与私密空间自动脱敏）、系统状态栏隐私分级通知（含通知栏一键复制验证码广播动作），以及覆盖账户空间、外观与刷新率、同步脱敏通知、手势撤回窗口、BYOK 三元配置（Base URL / Model / API Key）、安全锁、存储清理二次确认与零敏感信息诊断报告导出的 8 个设置子页。

## 待后续迭代完善能力

- 推进 `feature/android-client` 接入仓库根 `Taskfile.yml` 与 CI 自动构建门禁，后续按需扩展账号级独立代理（SOCKS5 / HTTP CONNECT）与超大历史归档分页回填。
