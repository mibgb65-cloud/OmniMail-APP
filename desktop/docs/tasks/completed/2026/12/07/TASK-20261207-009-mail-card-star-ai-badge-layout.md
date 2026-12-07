# TASK-20261207-009 优化邮件列表卡片 AI 摘要徽章与星标布局分离

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 48）
- 原始需求：用户反馈「这个AI摘要的位置和星标的位置重叠了，你看看怎么安排优化一下」。
- 范围：
  - 邮件卡片与列表：[MailCard.tsx](../../../../../../frontend/src/components/mail/MailCard.tsx)、[MailListBody.tsx](../../../../../../frontend/src/components/mail/MailListBody.tsx)、[main.tsx](../../../../../../frontend/src/main.tsx)。
  - 卡片徽章与响应式样式：[mail-card.css](../../../../../../frontend/src/styles/mail-card.css)、[mail-card-badges.css](../../../../../../frontend/src/styles/mail-card-badges.css)、[responsive.css](../../../../../../frontend/src/styles/responsive.css)。
  - 单元测试：[mail-card-star-ai-badge.spec.tsx](../../../../../../frontend/spec/mail-card-star-ai-badge.spec.tsx)。

## 现状与根因

1. 在 `MailCard.tsx` 中，`.mail-summary-badge`（`AI 已摘要`）、附件胶囊（`filesPill`）与星标提示（`starredPill`）原先共用卡片右下角同一个 `.mail-card-meta-right` 槽位，并通过 `!summarized && mail.starred` 与 `!summarized && mail.attachments.length > 0` 互斥遮蔽。
2. 一旦邮件生成了 AI 摘要（`summarized === true`），右下角星标位置即被 `AI 已摘要` 占据，星标状态与附件数量胶囊同时被覆盖隐藏；且列表卡片缺少独立直观的星标锚点与一键点亮/取消星标交互。

## 实际改动

1. **底部左侧静态分类徽章归组（邮箱来源 + `AI 已摘要`）**：
   - 底部左侧新增 `.mail-card-tags` 容器，将邮箱来源芯片（`.source-tag`）与升级为柔和靛紫微胶囊的 `.mail-summary-badge`（`sparkle` 图标 + `AI 已摘要` / `AI Summary`，`20px` 等高对齐）并排放置。
   - 超长自定义账户名称通过内部 `.truncate` 自动单行省略，不挤压或遮挡 `AI 已摘要` 徽章。
2. **底部右侧附件/状态胶囊与独立专属星标槽位**：
   - 解除 `!summarized` 对附件胶囊的互斥屏蔽，已摘要邮件仍完整展示回形针与附件数量/后缀胶囊。
   - 在卡片右下角末尾设立独立专属星标按钮 `.mail-card-star-btn`（及无回调只读场景下的 `.mail-card-star-indicator`），并在 `MailListBody.tsx` 接入 `mailStore.toggleStar([mail.id])`：
     - 已加星标邮件常驻展示暖金色实心星标（`aria-pressed="true"`），不再与 `AI 已摘要` 或附件胶囊争抢位置；
     - 未加星标邮件平时零宽度收起保持列表清爽，鼠标悬停或键盘聚焦卡片时平滑滑出，点击仅切换星标而不误触打开/切换当前阅读邮件（`e.stopPropagation()`），并遵循 `prefers-reduced-motion: reduce`。
3. **样式模块化与窄窗响应式适配**：
   - 抽离 `mail-card-badges.css` 并在 `main.tsx` 引入，同步在 `responsive.css` 适配 `<= 1024px` 窄窗口 `18px` 紧凑高度与 `10px` 字号；所有修改与新增手写源码文件严格控制在 `<= 200` 行以内。

## 验证结果

- 新增 `mail-card-star-ai-badge.spec.tsx`，验证「来源标签 + `AI 已摘要` + 附件胶囊 + 点亮态星标」四项同卡并存零遮蔽、点击星标按钮不冒泡触发 `onSelect`、以及英文紧凑只读模式渲染。
- 执行 `task format` 与 `task verify` 全量通过；未自动启动桌面应用。
