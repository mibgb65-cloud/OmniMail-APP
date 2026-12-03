# Android 端 Git 与协作工作流

本仓库多端共享 `feat/* → dev → test → prod` 受保护分支晋级规则，完整分支策略见桌面端 [`GIT_WORKFLOW.md`](../../../desktop/docs/development/GIT_WORKFLOW.md) 与根目录 [`AGENTS.md`](../../../AGENTS.md)。

1. 开发前先在 `android/docs/tasks/active/` 创建 `TASK-YYYYMMDD-NNN-short-name.md` 任务记录。
2. 保持变更聚焦在本端目录；若涉及跨端协议或根构建配置变更，需在受影响端分别记录或明确标注影响范围。
3. 完成后回填验证证据与提交哈希（未要求提交时标注「未提交」），并按日期归档至 `android/docs/tasks/completed/YYYY/MM/DD/`。