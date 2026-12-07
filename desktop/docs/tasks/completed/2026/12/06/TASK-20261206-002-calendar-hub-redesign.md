# 日历与日程工作台对齐 OpenPencil 34 号高保真设计重构

- 状态：Completed（实现提交 $sha，已通过全量门禁验证，提 PR 合入 `dev` 并同步构建 Alpha 36）
- 原始需求：用户反馈现有「日历与日程」页面（由早期 GPT 生成）排版粗糙且与 OpenPencil `34 · 日历邀请、日程视图与 AI 提取规范`（`154877538:485` 亮色、`154877538:1283` 暗色、`154877538:1761` 规格页）严重不符，确认全面对齐 34 号设计稿重做三栏主视图、支持多邮箱图层分色智能折叠、补充时间轴点击空白时段快捷建日程并打磨写信/阅读器日程卡片，验证通过后合入 `dev` 并打包 Alpha 36。
- 范围：
  - 日历三栏主视图与子组件：[CalendarWorkspace.tsx](../../../../../../frontend/src/components/calendar/CalendarWorkspace.tsx)、[CalendarStageHeader.tsx](../../../../../../frontend/src/components/calendar/CalendarStageHeader.tsx)、[CalendarSidebar.tsx](../../../../../../frontend/src/components/calendar/CalendarSidebar.tsx)、[CalendarMiniMonth.tsx](../../../../../../frontend/src/components/calendar/CalendarMiniMonth.tsx)、[CalendarPendingQueue.tsx](../../../../../../frontend/src/components/calendar/CalendarPendingQueue.tsx)、[CalendarTimeline.tsx](../../../../../../frontend/src/components/calendar/CalendarTimeline.tsx)、[CalendarWeekHeader.tsx](../../../../../../frontend/src/components/calendar/CalendarWeekHeader.tsx)、[CalendarEventChip.tsx](../../../../../../frontend/src/components/calendar/CalendarEventChip.tsx)、[CalendarMonthAgenda.tsx](../../../../../../frontend/src/components/calendar/CalendarMonthAgenda.tsx)、[CalendarAgendaView.tsx](../../../../../../frontend/src/components/calendar/CalendarAgendaView.tsx)、[CalendarDetails.tsx](../../../../../../frontend/src/components/calendar/CalendarDetails.tsx)、[CalendarAttendeesSection.tsx](../../../../../../frontend/src/components/calendar/CalendarAttendeesSection.tsx)、[CalendarNoteModal.tsx](../../../../../../frontend/src/components/calendar/CalendarNoteModal.tsx)、[CalendarSourceMail.tsx](../../../../../../frontend/src/components/calendar/CalendarSourceMail.tsx)、[CalendarRsvpButtons.tsx](../../../../../../frontend/src/components/calendar/CalendarRsvpButtons.tsx)、[CalendarJoinActions.tsx](../../../../../../frontend/src/components/calendar/CalendarJoinActions.tsx)、[CalendarPreferences.tsx](../../../../../../frontend/src/components/calendar/CalendarPreferences.tsx)、[calendarDates.ts](../../../../../../frontend/src/components/calendar/calendarDates.ts)、[calendarEvents.ts](../../../../../../frontend/src/components/calendar/calendarEvents.ts)、[calendarSources.ts](../../../../../../frontend/src/components/calendar/calendarSources.ts)。
  - 写信与阅读器卡片、模块化样式与单测：[ComposeCalendarCard.tsx](../../../../../../frontend/src/components/compose/ComposeCalendarCard.tsx)、[MeetingInviteCard.tsx](../../../../../../frontend/src/components/mail/reader/MeetingInviteCard.tsx)、[ReaderCalendarCard.tsx](../../../../../../frontend/src/components/mail/reader/ReaderCalendarCard.tsx)、[calendar.css](../../../../../../frontend/src/components/calendar/calendar.css)、[calendar-sidebar.css](../../../../../../frontend/src/components/calendar/calendar-sidebar.css)、[calendar-timeline.css](../../../../../../frontend/src/components/calendar/calendar-timeline.css)、[calendar-items.css](../../../../../../frontend/src/components/calendar/calendar-items.css)、[calendar-month-agenda.css](../../../../../../frontend/src/components/calendar/calendar-month-agenda.css)、[calendar-details.css](../../../../../../frontend/src/components/calendar/calendar-details.css)、[calendar-components.css](../../../../../../frontend/src/components/calendar/calendar-components.css)、[calendar-cards.css](../../../../../../frontend/src/components/calendar/calendar-cards.css)、[calendar.ts](../../../../../../frontend/src/i18n/calendar.ts)、[calendar.spec.tsx](../../../../../../frontend/spec/calendar.spec.tsx)。

## 实际改动

1. **左二栏（迷你月历 / 分色图层 / 待确认邀请队列）对齐 34 号画板**：
   - 调整纵向层级为「年月标题 + `< 今天 >`」→ 皇家蓝主按钮「`+ 新建日程 / 发起会议邀请` + 右侧快捷本地日程按钮」→ 「`一..日` 双位数字迷你月历卡（含日程圆点提示）」；
   - 新增 `calendarSources.ts` 服务商语义分色勾选框与多邮箱智能折叠（优先保留有日程及已筛选账号，超出 4 个自动收纳进「展开其余 N 个邮箱」并统一接入 `FadeScroll`），底部固定 `RFC 5545 iMIP 邮件原生同步` 状态栏；
   - 修复待确认队列 `0` 待办误挂黄色警告徽章问题，补齐冲突/空闲角标与三列紧凑 RSVP 操作栏。
2. **中栏（周时间轴 / 月视图 / 议程流）流体自适应与交互增强**：
   - 阶段顶栏补齐「`第 X 周 · UTC+XX`」胶囊、动态冲突预警胶囊、分段视图切换与 `G C` 快捷键标识；
   - 移除 `.cal-week` 原固定 `min-width: 590px` 并接入 `@container` 容器查询与 `FadeScroll`，展开右侧「智能体协同」栏时 7 天轨道完整同屏无截断；补齐 `GMT+X` 时区标尺、今日蓝色胶囊表头、左侧实时红字时刻与点击任意时段格快速弹出本地日程创建弹窗。
3. **右栏（日程详情与邮件溯源）与写信卡片打磨**：
   - 两项提醒/倒计时偏好开关固定沉底，未选中日程时居中展示空态引导与快捷新建入口；
   - 选中日程时补齐左上 `46×48` 双色日历撕页块、`ICS · SEQ:N` 徽章、`我的参会回执 (iMIP REPLY)` + 账户邮箱三态分色按钮、参会人统计汇总及双列等宽原邮件反跳卡；写信内联邀请卡同步升级冲突/空闲状态栏与 `RSVP=TRUE` 标识。

## 验证结果

- `pnpm exec vitest run spec/calendar.spec.tsx`：3 项测试全部通过（覆盖民用全天边界、ISO 周次与撕页日期、15 账号智能折叠与 Agent 来源归并、时间轴时段单击快捷建日程及议程流取消状态）。
- `task verify`：Wails 绑定、`gofmt`、Prettier、ESLint（0 error）、Node 测试、Vitest 全量测试套件、`go vet` 与 `go test ./...` 全部通过，所有手写文件均 `<= 200` 行。
- 未验证事项：跨时区夏令时切换瞬间的极端实机视觉观感待日常使用观察。
- 关联文档：[日历与日程](../../../../product/calendar.md)。
