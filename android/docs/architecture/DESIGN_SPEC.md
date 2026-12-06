# OmniMail-Mobile.fig 设计系统与全页面还原规范

本规范由主调度 Agent 通过 OpenPencil MCP 从 `E:\go\高保真设计图\OmniMail\OmniMail-Mobile.fig`（文档 `tab-2`）直接提取，作为 Android 前端实现与设计还原度验收的唯一基准。

## 1. 44 项 W3C DTCG 双模语义令牌（精确色值与尺寸）

### 浅色模式（Light Mode）
- **背景层**：`bgCanvas = #EFF2F6`（Level 0 冷灰蓝呼吸底板）、`bgCard = #FFFFFF`（Level 1 主白板）、`bgSurface = #F7F9FC`、`bgSubtle = #EAEFF5`、`bgSelected = #EDF3FF`、`bgNavActive = #FFFFFF`、`bgAiSurface = #F5F6FF`、`bgAiSubtle = #EAEDFF`
- **边框层**：`borderDefault = #E2E7F0`、`borderStrong = #CBD5E1`、`borderSelected = #93C5FD`、`borderAi = #D6DAFC`
- **文本层**：`textInk = #0F172A`（一级主字）、`textBody = #334155`（正文/主题）、`textSecondary = #526075`（次级摘要）、`textMuted = #5E6B7E`（辅助时间戳）
- **品牌色**：`brandPrimary = #141E2E`（主胶囊按钮底色）、`brandPrimaryInk = #FFFFFF`、`brandAccent = #2563EB`、`brandAi = #4F46E5`
- **语义状态色**：
  - 成功：`statusSuccess = #15803D` / `statusSuccessBg = #ECFDF3`
  - 警示：`statusWarning = #B45309` / `statusWarningBg = #FEF3C7`
  - 危险：`statusDanger = #BE123C` / `statusDangerBg = #FFF1F2`

### 深色模式（Dark Mode）
- **背景层**：`bgCanvas = #0B0E14`、`bgCard = #131822`、`bgSurface = #181F2C`、`bgSubtle = #1F2737`、`bgSelected = #1B2842`、`bgNavActive = #1B2332`、`bgAiSurface = #1A1B32`、`bgAiSubtle = #26284A`
- **边框层**：`borderDefault = #232B3A`、`borderStrong = #333E52`、`borderSelected = #3B82F6`、`borderAi = #343766`
- **文本层**：`textInk = #F1F5F9`、`textBody = #CBD5E1`、`textSecondary = #94A3B8`、`textMuted = #8292A8`
- **品牌色**：`brandPrimary = #F1F5F9`、`brandPrimaryInk = #0F172A`、`brandAccent = #60A5FA`、`brandAi = #818CF8`
- **语义状态色**：
  - 成功：`statusSuccess = #4ADE80` / `statusSuccessBg = #0F291E`
  - 警示：`statusWarning = #FBBF24` / `statusWarningBg = #2B2110`
  - 危险：`statusDanger = #FB7185` / `statusDangerBg = #2D1620`

### 间距、圆角与触控尺寸令牌
- **间距阶梯**：`xs = 4.dp`、`sm = 8.dp`、`md = 12.dp`、`lg = 16.dp`、`xl = 20.dp`、`xxl = 24.dp`
- **圆角阶梯**：`sm = 10.dp`（芯片/分段项）、`md = 14.dp`（搜索框/内部卡片）、`lg = 18.dp`、`elevatedSheet = 22.dp`（主内容悬浮白板顶部大圆角）、`sheet = 24.dp`（底部抽屉）、`pill = 999.dp`（悬浮底栏与主写信胶囊）
- **触控基准**：Android 最小触控热区 `48.dp`，标准设置行高 `52.dp`

## 2. 排印阶梯（Typography）

- **页面一级标题**（如「统一收件箱」）：`18.sp ~ 20.sp`，Bold（700），`letterSpacing = -0.4.sp`，`textInk`
- **二级区块/卡片标题**：`15.sp ~ 16.sp`，Bold（700），`textInk`
- **列表发件人/主强调**：`14.sp`，Bold（700），`textInk`（已读态降为 Medium `textBody`）
- **邮件主题/次强调**：`13.sp`，SemiBold（600）/ Medium（500），`textInk` 或 `textBody`
- **邮件摘要/辅助说明**：`12.sp`，Regular（400），`textSecondary`
- **微标签/计数/时间戳**：`11.sp ~ 11.5.sp`，Medium/SemiBold，支持等宽数字（Tabular Numbers `tnum`）
- **悬浮底栏页签文字**：`10.sp`，激活态 Bold `textInk`，默认态 Medium `textSecondary`

## 3. 三层空间材质与标志性骨架（390×844 单栏 & >=600dp 折叠屏双栏）

1. **Level 0 · Canvas（画布底板 `bgCanvas`）**：承载沉浸式状态栏避让区、工作区顶栏（38dp 彩色棱镜信封 Logo 砖块 + 标题与实时同步绿点副标题 + 右侧「本地加密」盾牌胶囊 + 空间头像按钮）、40dp 圆角搜索框（`r=14.dp`）以及多邮箱品牌胶囊横向滚动条（全部 / Gmail `#EA4335` / Outlook `#0078D4` / QQ `#F59E0B` 等）。
2. **AI 提炼横幅（`AiDigestCard`）**：位于邮件面板上方或阅读器顶部，`bgAiSurface` 底色 + `1.dp borderAi` 描边 + `sparkles` 图标（`brandAi` 色），展示待办提炼与快捷动作入口。
3. **Level 1 · Elevated Sheet（`22.dp` 悬浮主白板 `bgCard` + `1.dp borderDefault`）**：左右留白 `8.dp`，内部顶栏含分段控制器（`SegmentedTabs`：全部 / 未读 / 星标 / 附件，也可一键切入「对话收件箱」）与「全部已读」快捷按钮；列表行含 38dp 圆角彩色首字头像、发件人/时间/VIP 徽章、主题、摘要、验证码一键复制胶囊或附件芯片，支持左右滑动手势（归档/稍后处理）与底部撤销条，以及长按进入批量多选与 AI 汇总整理模式。
4. **Level 2 · Frosted Floating Dock（底部悬浮导航坞 + 写邮件主胶囊）**：
   - 手机单栏底部悬浮：左侧为圆角胶囊 `FloatingTabBar`（4 个一级页签：**收件箱**、**文件夹**、**Omni AI**、**设置**，激活项带胶囊柔和底色），右侧并列 `PrimaryComposePill`（`brandPrimary` 底色 + `square-pen` 图标 +「写邮件」文字，高 `54.dp`），底部预留滚动渐变遮罩与系统导航栏 `navigationBarsPadding()`。
   - 折叠屏/平板（宽度 `>= 600.dp`）：自动切换为双栏自适应布局（左侧导航轨/列表栏 + 右侧邮件阅读/详情面板并排展示，对应画板 `01.04`）。

## 4. 全画板业务页面清单（画板 01 ~ 14）

- **01 安全区与锁屏**：Edge-to-Edge 沉浸顶底栏、预测返回手势、生物识别安全锁遮罩（指纹/面容解锁工作空间）、`>=600dp` 折叠屏主从双栏。
- **02 首次启动与邮箱接入**：品牌欢迎与「零云端中转」承诺页 → 11 家邮箱服务商选择 → IMAP/JMAP 内联右对齐无边框配置表单（含归属空间、账户级三态独立代理入口与本地同步窗口） → 4 步实时握手（DNS/代理预检/TLS/IMAP/SMTP）与首次增量同步进度卡。
- **03 收件箱与多账号**：统一收件箱（浅/深双模，含多色品牌矢量胶囊、来源色标胶囊、未读蓝色时间戳、按需渲染的 `PDF`/附件/验证码/AI 胶囊与「更早 · 已读」分组栏）、工作区与多账号切换抽屉、保留品牌头像的轻量圆勾选批量多选栏、单手滑动归档/稍后处理与毛玻璃撤销条。
- **04 邮件详情与附件**：`< 收件箱 N` 胶囊返回顶栏 + 圆形上下文操作按钮、画布层大标题与来源/DKIM 安全胶囊、端侧 AI 编号摘要卡、原文/双语对照翻译切换、双列彩色格式标附件卡片、快捷回复建议胶囊，以及底部悬浮双胶囊快捷回复与 `AI 拟稿` 坞（点击平滑展开键盘输入栏）。
- **05 写信与待发送**：圆角模态写信抽屉（`取消` / `新邮件` / `[发送 | 定时]` 双段胶囊顶栏、细分割线无边框 `发件人 / 收件人 / 可折叠抄送 / 主题` 行、竖线引用签名、底部悬浮工具胶囊 + `AI 助写` 胶囊）、待发送队列（定时待发 / 弱网倒计时 / SMTP 异常状态胶囊卡片）。
- **06 文件夹、搜索与筛选**：Tab 2「文件夹与生产力中枢」（3 宫格指标卡 `对话收件箱 / 日历与日程 / 通讯录 VIP` + 2×2 彩色圆角图标 Bento 宫格 `星标邮件 / 本地附件库 / 稍后处理 / 待发送队列` + 三行收纳组 `草稿箱 / 已发送 / 归档` + 双列 `垃圾邮件 | 回收站` + 标签与自动化入口）、毫秒级全文搜索页、多维组合筛选底部浮层。
- **07 Omni AI 助手**：Tab 3「Omni AI 工作台中枢」（无边框提问中枢卡 + 空间/原文零上传状态芯片、今日晨间简报待跟进列表、2×2 高频智能指令 Bento 宫格、多轮语气拟稿抽屉与读信内联 AI 伴读抽屉）。
- **08 设置与安全**：Tab 4「设置主页」（实时搜索过滤栏、带叠放品牌徽标的独立账户空间卡片、单行多色圆角图标分组设置卡）及全部子页面（含 `08.03` 双列并排物理隔离空间选择卡与账户代理状态标、`08.05` 前台 `IMAP IDLE` + 五档历史同步窗口与断点静默回填进度卡、`08.11` 账户独立代理与 Fail-Closed 防泄漏路由抽屉）+ 系统小组件/通知脱敏预览（画板 `10`）。
- **09 空态与弱网异常**：Inbox Zero 清零空态、离线 Local-First 无损工作横幅、局部邮箱同步受阻与凭据修复浮层。
- **11 对话收件箱与聊天闭环**：People Chat 大一统双行对话列表（无常驻分类胶囊行，搜索栏右侧提供「全部对话 / 仅看未读 / 仅真人与多人讨论 / 仅通知与订阅」轻量筛选菜单，精简 VIP 头像栏，真人品牌蓝未读标与通知订阅静音灰未读标）、联系人纯文本对话气泡流（顶部游标加载与按联系人服务器补齐胶囊 + 自动剥离引用 + 仅话题首封内联轻量主题 + 气泡正下方独立小矩形附件卡片 + 底部悬浮毛玻璃聊天输入坞）、往来档案与群聊归并抽屉。
- **12 联系人与通讯录**：通讯录目录、联系人详情（VIP 星标与黑名单拦截开关）、重复联系人检测与一键合并。
- **13 日历与日程**：日程时间轴列表、日程详情与参会回执（接受/待定/谢绝 + 原信溯源）、发起邀请与 AI 提取邮件入历。
- **14 自动化规则与智能体邮箱**：本地自动化规则开关列表、休假外出自动回复（RFC3834）、订阅号一键退订与通知收纳匣、WorkBuddy / Muse 智能体邮箱配额状态卡。
