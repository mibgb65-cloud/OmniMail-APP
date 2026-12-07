# TASK-20261205-006：Android 端模拟器实机全屏走查、视觉与交互缺陷修复及签名标签补齐

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **提交哈希**：未提交（按协作规则保持工作区就绪待人工审阅提交）
- **关联文档**：[`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`PRD.md`](../../../../../product/PRD.md) · [`TESTING.md`](../../../../../development/TESTING.md)

## 1. 模拟器实机截图走查发现的问题

将客户端安装至 Android 15 模拟器（`OmniMail_Pixel_9_Pro_XL`，`1344×2992` / `480dpi`）逐页截图审查后，定位并一次性解决以下 7 类真实视觉与交互问题：

1. **富排版阅读器首屏空白与 AI 要点异步覆盖闪烁**：
   - `MailHtmlSandboxWebView` 在 Chromium 首帧绘制完成前 `contentHeight` 为 0，导致首屏下方出现留白；同时 `AiDataRepository.summarizeMessage` 在未配置云端网关时把全文逐行拆开覆盖掉精炼 `aiSummaryBullets`。
2. **底部悬浮导航坞遮挡长页面尾部内容 + 激活胶囊色值偏差**：
   - `FoldersHubScreen` 底部文件夹与 `OmniAiHubScreen` 底部「带入写信抽屉发送」按钮被 `FloatingBottomDock` 遮挡；导航坞激活滑块未使用规范 `bgNavActive`（`#FFFFFF` / `#1B2332`）。
3. **深色模式品牌色与首字头像全部变灰**：
   - `parseHexColor` 旧逻辑将亮度 `< 0.22f` 的彩色品牌色直接替换为灰蓝 `#94A3B8`，使 Gmail 红、Outlook 蓝、陈默绿在深色模式下全部失去色彩辨识度。
4. **虚拟化列表相邻卡片双倍边框横线**：
   - `LazyColumn` 每项各自绘制完整四边 `border(1.dp)`，与 `HorizontalDivider` 叠加导致行间横线发粗且贯穿头像左侧。
5. **横屏 / 折叠屏双栏（`>= 600dp`）顶栏重复元素拥挤**：
   - 左侧已有 `DualPaneNavigationRail` Logo，中间主列表 `WorkspaceHeader` 仍重复展示 Logo 与「本地加密」盾牌，且内嵌阅读器快捷回复栏高度偏高。
6. **People Chat 分类胶囊计数与筛选不一致 + 打开会话未自动消红点**：
   - 原首枚胶囊写「真人对话 4」但实际混显全部 6 条；`PeopleChatAggregator` 未将 `noreply@` / `notifications@` 自动识别为 `SUBSCRIPTION_DIGEST`。
7. **功能细节缺口**：
   - 收件箱「已读」按钮未过滤已读邮件；系统文件夹共用同一图标且 `OUTBOX` 未同步真实队列数；缺少 `#标签` 盲索引快捷筛选与写信自定义签名闭环。

## 2. 实际交付内容

1. **首屏零闪烁富排版沙盒与 AI 摘要防抖**：`MailHtmlSandboxWebView` 在 Chromium `onPageCommitVisible` 前无缝显示排版文本并在绘制后按 `ViewTreeObserver` 实时同步高度；`AiDataRepository` 优先保留已有精炼要点并过滤冒号短起首行。
2. **导航坞令牌对齐、安全区避让与连续无重叠卡片边框**：`FloatingBottomDock` 切换至 `bgNavActive` 浮起滑块并导出 `DockClearanceSpacer`（叠加 `navigationBarsPadding()`）；新增 `Modifier.omniSegmentedSheetItem` 绘制首尾圆角与中段左右双竖线，彻底消除双倍分隔线。
3. **深色模式保色相柔和提亮与双栏紧凑模式**：`parseHexColor` 改为向白色按比例插值提亮（保留红/蓝/绿原始色相）；`WorkspaceHeader(compactMode = isDualPane)` 在双栏下自动收起重复 Logo 与盾牌，内嵌 `InlineQuickReplyBar` 精简上下内边距。
4. **People Chat 四态分类、文件夹专属语义图标、`#标签` 检索与邮件签名闭环**：
   - `PeopleChatAggregator` 自动识别 `noreply`/`notifications` 归入「通知收纳」与 3+ 人归入「多人讨论」，`PeopleChatListScreen` 升级为「全部 / 真人对话 / 多人讨论 / 通知收纳」四枚准确胶囊，点击 VIP 头像直达对话且进入详情自动标已读；
   - `PrivateSearchIndex` 支持 `#标签` 盲索引，`FoldersHubScreen` 补齐 10 个系统文件夹专属彩色图标、真实 `OUTBOX`/`DRAFTS` 计数与 `#标签` 横向快捷检索芯片；
   - `AppSettingsSnapshot.mailSignature` 接入「设置 → 写信、签名与手势」保存与 `ComposeMailScreen`（`14.dp` 圆角输入框）新建邮件自动带入，版本号升级至 `0.1.0-alpha.7`（`versionCode = 7`）。

## 3. 验证结果

- **源码行数红线**：扫描 `android/` 下全部 `156` 个手写 `.kt`、`.kts`、`.xml` 文件，**0 个超过 200 行**，UTF-8 无 BOM。
- **全模块单测、Lint 与双包构建**：`:core:data:testDebugUnitTest`（41 项）、`:app:testDebugUnitTest`（8 项）、`:app:lintDebug`（0 Error）、`assembleDebug`（`31.81 MB`）与已签名 R8 包 `assembleRelease`（`4.65 MB`）全绿通过。
- **Android 15 模拟器实机复验**：覆盖安装 `v0.1.0-alpha.7` 后逐屏截图验证浅/深色统一收件箱、富排版 HTML 详情首屏、文件夹中枢顶底完整露出、AI 工作台底部按钮避让、圆角写信框自动签名、深色 People Chat 彩色头像与横屏双栏阅读器，全程 `AndroidRuntime:E` 崩溃数为 `0`。
