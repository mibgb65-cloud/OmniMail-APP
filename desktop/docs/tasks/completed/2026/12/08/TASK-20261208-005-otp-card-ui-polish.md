# TASK-20261208-005 消除「验证码智能提取」设置卡嵌套方框与表单排版打磨

- **状态**：Completed
- **创建日期**：2026-12-08
- **完成日期**：2026-12-08
- **实现提交**：`a8b8a0b`（`fix/otp-card-and-topbar-center`，全量 `task verify` 通过）

## 实际改动

- `desktop/frontend/src/components/settings/ai/OtpExtractCard.tsx`（190 行）：
  - 标题行改为左右对齐（标题居左、状态胶囊居右），与同页其他设置卡统一；
  - 引擎切换改为带浅色凹槽与白底激活态的紧凑分段控件（`.otp-engine-segment`），取消未选中项无边框漂浮感；确认区「取消」按钮补齐 `btn-secondary`。
- `desktop/frontend/src/components/settings/ai/OtpCloudFields.tsx`（130 行）：
  - 移除卡片内嵌套的圆角方框，改为上下 `1px` 分割线的扁平表单分区；
  - `Cloudflare Account ID` 与 `Workers AI API Token` 改为 2 列响应式网格排布（窄屏自动回落单列），令牌输入改用统一 `PasswordInput` 支持明文显隐切换；
  - 将原生 `<details>` 替换为带 `chevronRight`/`chevronDown` 图标的轻量展开开关，放在底部操作栏左侧，右侧对齐「清除令牌 / 测试连接 / 保存配置」按钮并补齐次按钮边框样式。
- `desktop/frontend/src/styles/otp-settings.css`（150 行，于 `main.tsx` 引入）与 `desktop/frontend/src/styles/otp.css`（155 行）：拆分设置卡样式与悬浮提取卡样式，保持所有文件 `<= 200` 行并适配浅/深双主题。

## 验证结果

- `prettier --write` / `tsc --noEmit` / `eslint .`（0 errors）：通过
- `vitest run --config vitest.config.ts src/components/settings/ai/OtpExtractCard.test.tsx`：2/2 通过
- `vite build --minify false --mode development`：通过
