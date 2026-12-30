# 最小化草稿胶囊改为悬浮不占用外壳高度

- 状态为 Completed，日期为 2026-12-29，改动尚未提交。
- 原始需求为「这个气泡把位置空间占用了，修复这个样式问题」。截图中最小化写信胶囊位于窗口右下角，外壳底部为它整条预留约 84px 空白带，工作区三栏整体上移。
- 原先 `.app-boot-stage:has(> .compose-dock) > .app-shell` 追加 `padding-block-end`，只有右侧胶囊落在底部空白带里。
- 范围包括桌面端最小化写信胶囊，以及会被它覆盖的底部工具条：阅读器页脚（缩放条与「问 Omni」）、快速回复框、WorkBuddy / Muse 阅读器底栏、对话回复框。保留胶囊现有位置、其他右下角浮卡叠放避让与交互行为。

## 实现与验证

- [草稿胶囊样式](../../../../../../frontend/src/styles/compose-dock.css)移除外壳底部占位，胶囊直接悬浮在右下角；`--workspace-dock-inset` 保留给连接进度、发信审批与验证码浮卡，使其继续叠在胶囊上方。
- 底部工具条在胶囊存在时为它让位：阅读区容器宽度不小于 560px 时页脚、底栏与快速回复框让出右侧空间，更窄时改为在底部留出胶囊高度；对话回复框以 760px 为界采用同样两种让位方式。WorkBuddy 与 Muse 阅读栏在胶囊存在时启用容器查询。[布局变量注释](../../../../../../frontend/src/styles/agent-dock-layout.css)同步更新。
- 使用开发构建样式与模拟工作区在 Chromium（ego-browser）核对 2048×1114、1280×720、1100×760 与 960×640 下邮件阅读（含停靠 AI 与窄阅读区）、对话回复框和 WorkBuddy 阅读底栏：外壳恢复满高，胶囊与底部工具条保持 12px 间距，无遮挡。
- desktop/frontend 下改动文件 Prettier、`vite build --minify false --mode development`、ConnectSyncDock 组件单测（3 项）与 `git diff --check` 通过。未启动桌面应用、未连接真实工作空间，未执行全量 `task verify`（工作区存在并行未提交改动）。
