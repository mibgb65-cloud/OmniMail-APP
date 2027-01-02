# TASK-20261231-002 弹窗与浮层轻盈风格一致性

状态：Completed
完成日期：2026-12-31
所属端：`desktop/`
关联规范：[DESIGN_SPEC.md](../../../../../architecture/DESIGN_SPEC.md)

## 原始需求

统一处理所有 modal 与弹窗/浮层的视觉，消除设计不一致，使关闭按钮与浮层外观和全局「云雾琉璃悬浮白纸」的轻盈风格保持一致。截图中「移动邮件至文件夹」与「新建本地日程」弹窗右上角关闭按钮带方框描边，与全局无边框图标按钮不一致。

## 现状与范围

- 通用 `ModalShell` 关闭按钮使用 `iconOutline`（`icon-btn-bordered` 方框描边），覆盖绝大多数弹窗；`space-modal` 曾单独用样式去掉该描边，属于局部补丁。
- `ExternalLinkConfirmModal` 自定义头部关闭按钮仍是 28px 方框描边；`DateTimePicker` 浮层翻月按钮也带方框描边。
- `SettingsPage` / `ComposeFooterBar` 关闭按钮已无边框，但尺寸与通用弹窗略有出入。
- 部分浮层未复用统一浮层令牌：`account-rename-popover` 硬编码浅色背景与较重阴影、深色单独覆写；`label-picker-popover` / `label-edit-popover` 圆角为 `--corner-12`；`translation-popover` 背景使用 `--bg-card`；写信弹窗圆角使用 `--radius-sheet`。
- 不改动 Muse / WorkBuddy 面板头部、规则表单中的 `iconOutline` 按钮等非弹窗场景。

## 实现计划

- 通用弹窗关闭按钮统一为 `variant="icon"` 无边框浅灰图标（32px 触控区、图标 15px），清除 `space-modal` 与 `ExternalLinkConfirmModal` 的方框描边样式；统一设置页与写信弹窗关闭按钮尺寸。
- 日期选择浮层的翻月按钮改为无边框图标按钮。
- 浮层统一复用 `--bg-popover` / `--border-popover` / `--radius-popover` / `--shadow-popover` 与共享浮层样式；写信弹窗圆角统一为 `--radius-modal`。
- 更新 `DESIGN_SPEC.md` 记录弹窗关闭按钮与浮层令牌约定。

## 预期验证

- 前端格式、Lint、类型检查、开发构建与相关单测通过。
- 检查浅色 / 深色下通用弹窗、ExternalLink 弹窗、设置弹窗、写信弹窗与相关浮层的关闭按钮、圆角、背景、描边与阴影一致。
- 不启动桌面应用、不创建提交与安装包。

## 实现结果

- [`ModalShell.tsx`](../../../../../../frontend/src/components/common/ModalShell.tsx) 关闭按钮改为无边框 `variant="icon"`（32px 触控区、15px 图标），与设置、写信等全局图标按钮一致；[`space-modal.css`](../../../../../../frontend/src/styles/space-modal.css) 删除原 `icon-btn-bordered` 去描边补丁。
- [`ExternalLinkConfirmModal.tsx`](../../../../../../frontend/src/components/overlays/ExternalLinkConfirmModal.tsx) 与 [`external-link-tokens.css`](../../../../../../frontend/src/styles/external-link-tokens.css) 去掉自定义方框关闭样式；[`DateTimePicker.tsx`](../../../../../../frontend/src/components/common/DateTimePicker.tsx) 浮层翻月按钮改为无边框图标按钮。
- [`SettingsPage.tsx`](../../../../../../frontend/src/components/settings/SettingsPage.tsx)、[`settings-layout.css`](../../../../../../frontend/src/styles/settings-layout.css)、[`ComposeFooterBar.tsx`](../../../../../../frontend/src/components/compose/ComposeFooterBar.tsx)、[`ProviderConnectShell.tsx`](../../../../../../frontend/src/components/onboarding/ProviderConnectShell.tsx) 统一关闭按钮为 32px 无边框图标（15px 图标）；[`compose.css`](../../../../../../frontend/src/styles/compose.css) 写信弹窗圆角改为 `--radius-modal`。
- 浮层统一复用共享令牌：[`account-rename-popover.css`](../../../../../../frontend/src/styles/account-rename-popover.css) 去掉硬编码浅色背景、深色覆写与较重阴影；[`label-popover.css`](../../../../../../frontend/src/styles/label-popover.css) 圆角改为 `--radius-popover`；[`mail-translation.css`](../../../../../../frontend/src/styles/mail-translation.css) 背景改为 `--bg-popover`。
- 更新 [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) 记录弹窗关闭按钮与浮层令牌约定。

## 验证结果

- `prettier --check`（改动文件）通过；`pnpm lint`、`pnpm typecheck`、`pnpm build:dev`、`git diff --check` 通过。
- 前端全量单测通过：Node 测试与 Vitest `137 个文件 / 357 项` 全部通过（含 `calendarModal`、`compose-drop-surfaces`、`legal-doc-modal`、`mail-translation-channels` 定向复核）。
- 未启动桌面应用做实机截图复核；未执行 Go 测试与打包（本次仅改前端样式与组件）。
