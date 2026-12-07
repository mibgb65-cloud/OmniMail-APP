# 新建本地日程弹窗与邮件 AI 提取日程全链路体验重构

- 状态：Completed（实现提交 `08646e5`，已通过全量 `task verify` 门禁并提 PR 合入 `dev`）
- 原始需求：
  1. 用户上传「日历与日程 → 新建本地日程」截图，反馈弹窗遮罩残缺、头尾按钮布局失衡、时区与表单控件排版粗糙。
  2. 用户补充两张邮件阅读器「AI 提取日程」截图，反馈每封普通邮件标题下方常驻按钮突兀、点击后遮罩被困在可滚动正文内部（长会话中弹窗偏移至滚动条中段、顶栏/回到顶部胶囊/底部回复框裸露在外）且隐私确认弹窗内容与单按钮布局简陋。
- 范围：
  - 全屏 Portal 弹窗层与键盘退场基座：[PortalModalLayer.tsx](../../../../../../frontend/src/components/common/PortalModalLayer.tsx)、[CalendarNoteModal.tsx](../../../../../../frontend/src/components/calendar/CalendarNoteModal.tsx)、[CalendarExtractionConsent.tsx](../../../../../../frontend/src/components/calendar/CalendarExtractionConsent.tsx)。
  - 日程表单与时间智能联动：[CalendarEventFields.tsx](../../../../../../frontend/src/components/calendar/CalendarEventFields.tsx)、[CalendarScheduleBox.tsx](../../../../../../frontend/src/components/calendar/CalendarScheduleBox.tsx)、[calendarDates.ts](../../../../../../frontend/src/components/calendar/calendarDates.ts)、[useCalendarConflictCheck.ts](../../../../../../frontend/src/components/calendar/useCalendarConflictCheck.ts)、[CalendarWorkspace.tsx](../../../../../../frontend/src/components/calendar/CalendarWorkspace.tsx)、[ComposeCalendarCard.tsx](../../../../../../frontend/src/components/compose/ComposeCalendarCard.tsx)、[iconRegistry.ts](../../../../../../frontend/src/components/common/iconRegistry.ts)。
  - 邮件阅读器与对话气泡 AI 提取日程重构：[calendarExtractBus.ts](../../../../../../frontend/src/components/calendar/calendarExtractBus.ts)、[useAiScheduleController.ts](../../../../../../frontend/src/components/calendar/useAiScheduleController.ts)、[AiScheduleSuggestionCard.tsx](../../../../../../frontend/src/components/calendar/AiScheduleSuggestionCard.tsx)、[AiSchedulePreviewBody.tsx](../../../../../../frontend/src/components/calendar/AiSchedulePreviewBody.tsx)、[ReaderCalendarCard.tsx](../../../../../../frontend/src/components/mail/reader/ReaderCalendarCard.tsx)、[ReaderSubjectSection.tsx](../../../../../../frontend/src/components/mail/reader/ReaderSubjectSection.tsx)、[ChatBubbleCard.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleCard.tsx)、[ChatBubbleHoverBar.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleHoverBar.tsx)。
  - 样式、国际化词条与单元验证：[calendar-cards.css](../../../../../../frontend/src/components/calendar/calendar-cards.css)、[calendar-form.css](../../../../../../frontend/src/components/calendar/calendar-form.css)、[calendar-ai-extract.css](../../../../../../frontend/src/components/calendar/calendar-ai-extract.css)、[calendar.ts](../../../../../../frontend/src/i18n/calendar.ts)、[zh/calendar.ts](../../../../../../frontend/src/i18n/zh/calendar.ts)、[en/calendar.ts](../../../../../../frontend/src/i18n/en/calendar.ts)、[calendarModal.spec.tsx](../../../../../../frontend/spec/calendarModal.spec.tsx)、[aiScheduleExtract.spec.tsx](../../../../../../frontend/spec/aiScheduleExtract.spec.tsx)。

## 实际改动

1. **修复两处弹窗 `position: fixed` 被容器查询与变换包含块劫持**：
   - 新增 `PortalModalLayer` 将 `CalendarNoteModal` 与 `CalendarExtractionConsent` 统一 Portal 挂载至 `document.body`，脱离 `.calendar-workspace`（`container-type: inline-size`）、`.route-main-stage`（`will-change: transform`）与 `.reader-motion-stage`（`transform: translateY(0)`）的包含块束缚，实现完整全窗口遮罩与视口居中；
   - 复用 `overlay-motion-root` 进退场动画并支持嵌套浮层（`DateTimePicker` / `CustomSelect`）优先收起的分层 `Escape` 键盘关闭。
2. **「新建本地日程」弹窗与通用日程表单升级**：
   - 补齐头部「本地新建日程」绿点徽章、本地隐私副标题与「改发会议邀请」一键带入写信窗入口；底部左置动态校验/实时冲突提示，右置归组的「取消 + `AsyncActionButton` 加入本地日历」，保存后自动跳转对应日期并弹出成功提示；
   - 重构 `CalendarEventFields` 与 `CalendarScheduleBox`：移除占满半行的假时区灰框，整合「起止时间 + 时区微胶囊 + 全天复选框 + 30 分钟~2 小时快捷时长胶囊」，修改开始时间自动保持原有时长顺延结束时间，补齐必填标题自动聚焦、回车保存、`mapPin`/`video` 前缀图标、中英占位符并消除文本域原生拖拽斜纹。
3. **邮件阅读器与对话气泡「AI 提取日程」全链路重构**：
   - 阅读器未提取前将轻量 `✨ AI 提取日程` 胶囊收纳至主题上方徽章栏右侧（零额外纵向行高），对话收件箱收纳至 `ChatBubbleHoverBar` 悬浮工具条（消除每条收件气泡下方的常驻紫按钮）；
   - 升级 `CalendarExtractionConsent` 对齐 `AiConsentModal` 规范，清晰列出包含内容、排除内容、当前模型与日历不自动入库守卫，底部左置「前往 AI 设置」、右置「取消 + 同意并提取」；
   - 挂载时零网络静默查询本地 SQLite（`consentConfirmed = false`）自动回显已入库或已缓存的提取建议，补齐提取中流光状态卡、可重试/可关闭的空结果条、双色日历撕页与会议平台识别预览卡及编辑态实时冲突复核。

## 验证结果

- `task verify` 全量通过：Wails 绑定生成、`gofmt`、Prettier、ESLint（0 error）、前端开发构建、178 项 Node 测试、48 组共 90 项 Vitest 测试（含新增 `calendarModal.spec.tsx` 与 `aiScheduleExtract.spec.tsx`）、`go vet`、`go test ./...` 与 Go 开发版二进制构建全部通过；所有手写源码与样式文件均控制在 `<= 200` 行。
- 未验证事项：未启动桌面端实机窗口，真实云端 BYOK 大模型实时提取延迟下的视觉节奏待日常使用检验。
- 关联文档：[日历与日程](../../../../product/calendar.md)。
