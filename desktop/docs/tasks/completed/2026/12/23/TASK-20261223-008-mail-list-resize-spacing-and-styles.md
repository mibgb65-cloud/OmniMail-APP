# TASK-20261223-008：邮件列表拖动调宽、头像左留白收紧与卡片/分隔线样式区分

- 状态：`Completed`
- 所属端：`desktop/`
- 关联规范：[DESIGN_SPEC.md](../../../../../architecture/DESIGN_SPEC.md)

## 原始需求

1. 头像与邮件概览区域（邮件列表栏）支持拖动调整并减少宽度；
2. 收紧邮件行中头像左侧过多的留白；
3. 保留「卡片」与「分隔线」两种邮件列表样式。用户复核后要求卡片恢复改动前的轻盈感，去掉每封邮件的独立框线、投影和衬底。

## 实际改动

1. **邮件列表栏拖动调宽**：新增 `useMailListLayout.ts`、`useWorkspaceStageLayout.ts`、`MailListResizeHandle.tsx` 与 `mail-list-resize.css`，接入 `App.tsx`、`useAiPanelResize.ts` 与 `MailListPane`/`ChatListPane`/`WorkBuddyListPane`/`MuseThreadListPane`；支持指针拖拽（最窄 `220px`、最宽动态受阅读区最小宽度保护且上限 `480px`）、双击恢复默认、键盘微调与 `localStorage` 持久化；补充窄宽度（`220–280px`）容器自适应样式。
2. **收紧头像左侧留白**：将 `.mail-message-row` 改为双列网格（`var(--avatar-size) minmax(0, 1fr)`）并将 6px 未读圆点定位于紧致左槽内且与头像垂直居中，显著减少左侧空隙。
3. **区分卡片与分隔线样式**：
   - `data-mail-list-style="card"`：恢复透明底和 4px 间距，悬停、选中时浮现柔和圆角底色。
   - `data-mail-list-style="divider"`：通栏直角行，行间距为零，水平分隔线使用 `1px solid var(--border-default)`。

舞台统一测量侧栏与列距。普通布局为阅读区预留 340px，AI 停靠时按样式变量预留 480px，面板最小宽度为 280px。窗口收窄时临时限制列表宽度，放宽后恢复用户值。拖动结束时写入 `omnimail.mail-list-width`，双击清除偏好，方向键每次调节 8px，按住 Shift 调节 32px，Home 和 End 定位到当前上下限。

## 验证结果

- 新增 [mail-list-resize.spec.tsx](../../../../../../frontend/spec/mail-list-resize.spec.tsx) 的五项测试，覆盖宽度限制、指针捕获及取消、键盘、持久化、重置、切换列表和 AI 联动。
- Chromium 使用模拟数据渲染真实组件，检查默认宽度、220px、236px、280px、中英文、浅深主题、触控模拟、勾选模式及骨架屏。卡片默认头像左距 21px，236px 窄栏左距 18px，窄栏分隔线模式左距 13px。未读点和头像垂直中心偏差为零。四种列表的滚动轨道均与手柄分开，819px 宽时两个智能体邮箱纵向排列并隐藏手柄。长文本按可用空间单行省略。
- 并行任务正在修改引导页、翻译设置和发件人聚合。最终以 `a37d0e71` 的 Go 代码、已有方案 A 前端和本轮改动创建隔离副本，重新生成绑定，依次通过 `pnpm format`、`pnpm format:check`、`pnpm lint`、`pnpm build:dev`、`pnpm test`。Node 191 项、Vitest 317 项共 508 项通过。`task go:vet`、`task go:test`、`task go:build` 通过。
- 共享工作区通过 10 项列表及外观测试、Vite 开发构建、23 个涉及文件的格式和行数检查、`git diff --check`。复核时涉及的文件最长 195 行。共享工作区全量格式检查受其他任务影响，`pnpm build:dev` 的类型检查遇到引导页 `OnboardingScreen.tsx` 的 `BrandLogo` 未使用导入，完整验证结果以上述隔离副本为准。
- 验证范围为前端浏览器与开发构建。未启动桌面应用，未打包，未提交。
