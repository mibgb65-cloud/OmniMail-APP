# Android 端任务记录

在 Android 端（`android/`）开发改动开始前，于 `android/docs/tasks/active/` 创建 `TASK-YYYYMMDD-NNN-short-name.md`；当天从 `001` 递增。记录原始需求、范围、当前行为、实现计划及预期验证。

```text
Planned → In Progress → 实现与验证 → Completed → completed/YYYY/MM/DD/
```

- **按端隔离**：Android 端的小任务仅记录在 `android/docs/tasks/` 下，不混入根目录或其他端（桌面端见 [`desktop/docs/tasks/`](../../../desktop/docs/tasks/README.md)，iOS 端见 [`ios/docs/tasks/`](../../../ios/docs/tasks/README.md)）。
- **按年/月/日三级归档**：任务完成后，按任务日期归入 `completed/YYYY/MM/DD/`（例如 `completed/2026/12/03/TASK-20261203-001-xxx.md`）。从 `active/` 移入 `completed/YYYY/MM/DD/` 时目录层级加深 3 层，若文档内含本地相对链接须同步调整 `../` 层级。
- 依赖外部输入而暂停时标记 `Blocked`，写清障碍和恢复条件；取消的任务标记 `Cancelled` 并按年月日归档。
- 完成前补充实际改动、验证结果、没有验证的事项和关联文档。同步更新真正受影响的文档，不把它们的内容复制进记录。
- 用户要求提交时记录实现提交号；没提交则明确标注。归档的是任务历史，不代表代码已提交或发布。
- `active/` 无任务时可不存在，开始新任务时创建；`plans/CURRENT.md` 只跟踪本端总体状态。