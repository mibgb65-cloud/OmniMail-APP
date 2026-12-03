# 多端文档体系下沉与任务按年月日三级归档规范重构

- 状态：Completed（未提交，按用户未要求提交保持工作区修改状态）
- 原始需求：仓库后续将并行开发安卓端与 iOS 端，需在主目录下规范建立多端目录（`desktop/`、`android/`、`ios/`），将原主目录下的 `docs/` 文档系统按端下沉到各自模块内的 `docs/`，避免多端小任务混杂在根目录；同时将任务归档目录从原有的「年-月（`YYYY-MM`）」升级为「年/月/日（`YYYY/MM/DD`）」三级文件夹。
- 范围：
  - 工作树清理：`Android/`（原 `feat/android` Git Worktree）迁至 `../OmniMail-APP-worktrees/feat-android`。
  - 桌面端文档迁移与历史任务重排：[`desktop/docs/`](../../../../../README.md)、[`desktop/docs/tasks/README.md`](../../../../README.md) 及全部 140 份历史归档任务。
  - 移动端文档体系初始化：[`android/docs/`](../../../../../../../android/docs/README.md)、[`ios/docs/`](../../../../../../../ios/docs/README.md)。
  - 根规则与工作流对齐：[`AGENTS.md`](../../../../../../../AGENTS.md)、[`README.md`](../../../../../../../README.md)、[`.github/workflows/ci.yml`](../../../../../../../.github/workflows/ci.yml)、[`.github/workflows/release.yml`](../../../../../../../.github/workflows/release.yml)。

## 实际改动

- **释放顶层目录并统一全小写多端模块**：使用 `git worktree move` 将原占用根目录的 `Android/` 工作树移至 `../OmniMail-APP-worktrees/feat-android`，在仓库根目录建立与 `desktop/` 对齐的 `android/`、`ios/` 顶层目录，移除根目录 `docs/`。
- **桌面端文档下沉与 140 份历史任务按 `YYYY/MM/DD` 重排**：将原 `docs/` 下全部文档与截图资产迁入 `desktop/docs/`，把 `tasks/completed/YYYY-MM/` 下 140 份历史任务按文件名日期自动拆分归入 `desktop/docs/tasks/completed/YYYY/MM/DD/` 三级文件夹，重写迁移后相对深度变化的 362 处本地链接（含修正 4 份历史归档任务中的绝对 `file:///` 路径与层级偏差）。
- **初始化 `android/docs/` 与 `ios/docs/` 独立文档骨架**：为移动端分别建立包含 `product/`、`architecture/`、`decisions/`、`development/`、`plans/`、`releases/` 与 `tasks/`（`active/` → `completed/YYYY/MM/DD/`）的标准文档结构。
- **更新根规范与 CI / Release 脚本**：同步更新根 [`AGENTS.md`](../../../../../../../AGENTS.md)、[`README.md`](../../../../../../../README.md)、[`GIT_WORKFLOW.md`](../../../../../development/GIT_WORKFLOW.md) 与 [`releases/README.md`](../../../../../releases/README.md)；[`ci.yml`](../../../../../../../.github/workflows/ci.yml) 纯文档快通道扩展支持 `(desktop|android|ios)/docs/**`，[`release.yml`](../../../../../../../.github/workflows/release.yml) 更新日志路径切换至 `desktop/docs/releases/$TAG.md`（并保留历史标签回退兼容）。

## 实际验证

- 全仓 Markdown 相对链接核验（覆盖根 `README.md`、`AGENTS.md` 及 `desktop/`、`android/`、`ios/` 下全部 190 份 `.md` 文件）：0 失效本地链接，且无 NUL/乱码编码异常。
- 核对 `.github/workflows/ci.yml` 纯文档快通道正则对新旧文档路径的匹配行为及 `.github/workflows/release.yml` 发版说明路径引用。
- **未验证事项**：本次改动仅涉及文档重构与 CI/Release 工作流路径配置，未改动桌面端前后端业务源码，未启动桌面应用，未打包发布安装程序，也未创建 Git 提交。

关联：[桌面端文档索引](../../../../../README.md) · [桌面端任务规范](../../../../README.md) · [Android 文档索引](../../../../../../../android/docs/README.md) · [iOS 文档索引](../../../../../../../ios/docs/README.md)
