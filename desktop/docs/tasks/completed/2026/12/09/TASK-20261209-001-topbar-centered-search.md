# TASK-20261209-001 固定顶栏搜索框真居中布局

- **状态**：Completed
- **创建日期**：2026-12-09
- **完成日期**：2026-12-09
- **实现提交**：`1bc3031`（`fix/otp-card-and-topbar-center`，全量 `task verify` 通过）

## 实际改动

- **根因**：`.topbar` 原先使用 `display: flex; justify-content: space-between` 且搜索框依靠 `margin: 0 auto`，导致搜索框只在左右两侧的剩余间隙中居中；一旦左侧出现同步异常/日程倒计时，或右侧出现「新版本更新」胶囊与 Windows 三键，搜索框就会明显左右位移。
- **方案**：
  - `desktop/frontend/src/styles/topbar.css`：将 `.topbar` 改为三栏等翼网格 `grid-template-columns: 1fr minmax(220px, var(--topbar-search-max)) 1fr`（`--topbar-search-max: clamp(220px, 30vw, 460px)`），左右列由等宽 `1fr` 托住中央搜索框，且右侧保持 `min-width: max-content` 防止窄屏裁剪窗口控制键；
  - `desktop/frontend/src/styles/windows.css`：将 Windows 顶栏左侧 `14px` 内边距移至 `.topbar-left`，使 `.topbar` 本身 `padding: 0`，确保搜索框严格对齐整个窗口的几何中心；
  - `desktop/frontend/src/styles/topbar-update.css` 与 `desktop/frontend/src/styles/responsive.css`：在 `<= 1280px`（含更新胶囊）与 `<= 1024px` 窄屏断点下平滑退让为 `auto minmax(180px, 1fr) auto`，保证绝不重叠或裁切两侧按钮。

## 验证结果

- `prettier --check .`：通过
- `vite build --minify false --mode development`：通过
