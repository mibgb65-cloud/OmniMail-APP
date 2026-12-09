# OmniMail 协作规则

- 仓库按端划分为 `desktop/`（桌面端：Wails v3 + Go + React + TypeScript）、`android/`（Android 端）与 `ios/`（iOS 端）；更改或确立各端核心选型需说明取舍并在对应端的 `docs/decisions/` 记录 ADR。
- 文档体系按端独立维护在 [`desktop/docs/`](desktop/docs/README.md)、[`android/docs/`](android/docs/README.md) 与 [`ios/docs/`](ios/docs/README.md)，仓库根目录不再放置 `docs/`。非平凡改动先看所属端的 `docs/product/PRD.md`、`docs/architecture/OVERVIEW.md` 和 `docs/plans/CURRENT.md`（例如桌面端：[产品范围](desktop/docs/product/PRD.md)、[架构](desktop/docs/architecture/OVERVIEW.md)、[当前状态](desktop/docs/plans/CURRENT.md)）。
- 开发改动开始前在所属端的 `<platform>/docs/tasks/active/` 建立任务记录（规范见 [桌面端任务流程](desktop/docs/tasks/README.md) · [Android 任务流程](android/docs/tasks/README.md) · [iOS 任务流程](ios/docs/tasks/README.md)），写清范围、方案和验证；完成后统一按**年/月/日三级目录**归档至 `<platform>/docs/tasks/completed/YYYY/MM/DD/`（若记录内含本地相对链接，归档时同步调整 `../` 层级）。
- 保持变更聚焦，新增外部输入必须在可信边界校验；不提交或记录账号令牌、邮件内容等敏感数据。用户可见文案和非显而易见的实现注释默认用简体中文。
- 各端手写源码文件须控制在 200 行以内，目录按功能模块采用清晰的树状分层结构组织，避免单文件膨胀或扁平堆积。
- 代码改动使用 `task verify`（或对应端验证命令）验证；纯文档修改核对链接和命令（线上纯文档 MR 自动走轻量链接核验快通道，免执行编译与单测）。工程规则变化需在同一次改动中更新对应文档。
- 普通构建使用 `task build`，只生成开发程序。未明确要求时，不启动应用、不做发布包，也不创建 Git 提交。
- 线上发版严格执行「先入库更新文档，再推标签由机器人发布」：发布桌面端 `test`（`vX.Y.Z-beta.N`）或 `prod`（`vX.Y.Z`）前，必须在 [`desktop/docs/releases/`](desktop/docs/releases/README.md) 新增对应版本更新文档 `desktop/docs/releases/<tag>.md` 并合入目标分支，随后推送标签由 GitHub Actions 机器人自动读取该文档创建并发布 Release（详见 [Git 与发版工作流](desktop/docs/development/GIT_WORKFLOW.md)）。
