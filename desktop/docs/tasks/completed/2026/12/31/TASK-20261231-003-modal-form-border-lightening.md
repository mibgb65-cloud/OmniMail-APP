# TASK-20261231-003 弹窗表单轻盈化与行式分组

状态：Completed
完成日期：2026-12-31
所属端：`desktop/`
关联规范：[DESIGN_SPEC.md](../../../../../architecture/DESIGN_SPEC.md)
前置任务：[TASK-20261231-002 弹窗与浮层轻盈风格一致性](TASK-20261231-002-modal-popover-lightweight-consistency.md)

## 原始需求

日历日程等弹窗仍不够轻盈，输入框、日期选择器等表单控件的边框过于抢眼；后续反馈依次为「border 太抢眼」「你这不是更抢眼了？哪里轻盈了？」「很乱没有章法」，最终在对比页中选定「02 B · 白纸行式分组」。

## 现状与范围

- 初始弹窗表单为白底描边控件，日程弹窗的时间面板另铺浅灰底，内部日期触发器又是白底描边，形成层叠框线。
- 第一次尝试柔底发丝边（灰底 + 发丝描边）被用户指出比原样更抢眼，已撤回；第二次改为全局发丝下划线，因日历弹窗缺少分组节奏被指出「很乱没有章法」。
- 本轮按用户选定的「白纸行式」重构新建本地日程弹窗表单；不改弹窗结构、文案、底栏按钮；写信日程邀请卡与 AI 日程建议卡保持原表单布局与样式。

## 实现方案

- 恢复 [`calendar-form.css`](../../../../../../frontend/src/components/calendar/calendar-form.css) 为基线样式，避免影响写信邀请卡、AI 日程建议卡等非弹窗场景。
- 新增 [`calendar-form-rows.css`](../../../../../../frontend/src/components/calendar/calendar-form-rows.css)，仅由 [`CalendarNoteModal.tsx`](../../../../../../frontend/src/components/calendar/CalendarNoteModal.tsx) 引入；[`CalendarEventFields.tsx`](../../../../../../frontend/src/components/calendar/CalendarEventFields.tsx) 新增 `rowLayout` 属性并由日历弹窗传入。
- 行式表单：标题独立一行无框大字；时间组抬头下按行排列开始、结束、时长；详情按行标签居左（84px 列）、控件居右；行间用 `--border-hairline` 发丝线；行内聚焦使用 `--bg-surface` 浅柔底 + 2px `--focus-ring`；时长分段保持中性分段样式，不撑满整行。
- 弹窗内其它输入继续沿用 [`modals.css`](../../../../../../frontend/src/styles/modals.css) 的发丝下划线规则，并排除 `pcm-modal-card` 与 `cal-note-modal-card`；标签、写信超链接、添加邮箱目录等紧凑浮层的发丝下划线保持一致。
- 更新 [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md)，移除未采用的「柔底发丝边」规则，写入白纸行式与用户选定记录。

## 验证结果

- `prettier --write`（改动文件）通过；`pnpm lint`、`pnpm typecheck`、`pnpm build:dev`、`git diff --check` 通过。
- Vitest 全量通过：`137 个文件 / 357 项`。
- Node 测试存在 1 项与本次改动无关的存量失败：`tests/custom-select.test.mjs` 断言 `CreateFolderModal.tsx` 开启 `showSublabelInTrigger`，该文件与文件夹位置选择相关改动不在本次范围，未修改。
- 通过本地预览核对浅色、深色、窄窗与行内聚焦状态；未启动桌面应用实机截图，未执行 Go 测试与打包。
- 未创建 Git 提交。

## 过程记录

- 轮次 1（用户：border 太抢眼）：先尝试柔底发丝边，用户反馈更抢眼，撤回。
- 轮次 2（用户：很乱没有章法）：全局发丝下划线仍显零散，在 `.oil-ui/modal-lightweight-20261231/explore/` 输出「现状 / 柔和分组面板 / 白纸行式分组」三版对比页供挑选。
- 轮次 3（用户：01：选 02 B · 白纸行式分组）：按选定方向实装，改前改后拼图见 `.oil-ui/modal-lightweight-20261231/shots/round-3/compare/stitch.png`。
