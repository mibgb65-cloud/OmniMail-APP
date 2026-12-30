# TASK-20261229-009 · 默认开启命令行权限并支持自动化调用 Shell

## 原始需求

默认值改为开启，并保留逐条确认，并且自动化也支持调用 shell。

## 范围

- 工作空间设置「命令行与高级权限」默认值改为开启；已有工作空间的一次性迁移到开启，迁移后用户仍可手动关闭并持久化。
- 前台会话与后台自动化均保留逐条命令确认，不提供或复用会话级授权。
- Omni AI 后台自动化可在开启高级权限时调用 `run_command`，每次执行仍需确认；快捷技能与只读续接仍不可用。
- Codex 后台自动化继承工作空间高级权限；命令审批通过现有确认卡完成。后台等待确认时运行记录显示「等待你确认」并发送自动化通知，确认后继续执行。
- 其他 CLI 后台请求仍默认拒绝非逐条命令权限。
- 更新设置文案、测试与相关文档；不涉及 Android / iOS，不创建 Git 提交，不启动应用。

## 当前行为

- `omniAdvancedPermissions` 默认关闭；旧工作空间已持久化 `false`，仅修改默认值不会让现有工作空间生效。
- `internal/omniagent/skills.go` 对后台运行只允许 `reply_preview`，自动化无法使用 `run_command`。
- `runCodexAutomation` 固定传递 `false`，`executeTurnAsync` 对后台再次清零高级权限，`RequestToolPermission` 对全部后台请求直接拒绝。

## 完成情况

1. 配置与迁移：`AppSettings` 增加 `settingsVersion`，默认值为开启；加载旧版配置时一次性迁移为开启并落盘，已迁移配置可手动关闭并保持关闭。
2. Omni AI：后台自动化在高级权限开启时允许 `run_command`，确认规则仍为逐条暂停；快捷技能和只读续接不可用。更新工具描述和后台提示。
3. 本机智能体：后台继承工作空间高级权限；仅 `PerCommand` 请求进入确认，`allow_session` 降级为 `allow_once` 且不缓存授权。等待期间自动化运行状态更新为 `waiting_permission` 并广播事件，确认后恢复 `running` 并在结束时正常完成。
4. 运行恢复：`automation.Recover` 不再清理 Omni 可恢复的等待任务，仍处理遗留的 Codex 等待记录。
5. 前端与文档：设置默认值、缺失字段回退、设置和自动化文案同步更新；更新 ADR-004、ADR-011、架构总览、本地集成、测试说明、当前计划及对应测试。

## 验证结果

- Go：`gofmt -l .` 无输出，`go vet ./...` 通过，`go test ./... -count=1` 全部包通过（`services` 54.3s）。
- 新增/更新测试：`TestAdvancedPermissionsDefaultAndMigration`、`TestRunCommandAllowsAdvancedModeIncludingBackground`、`TestOmniAutomationRunCommandConfirmsAndExecutes`、`TestCLIAgentAutomationUsesAdvancedPermissions`、`TestCodexAutomationCommandsConfirmOneByOne` 等通过。
- 前端：`pnpm typecheck`、`pnpm lint`、Prettier 检查通过；`pnpm test` 通过（132 个测试文件、340 个测试）；`pnpm build:dev` 通过。
- 按任务约束未启动桌面应用做实机验收，未创建 Git 提交。
