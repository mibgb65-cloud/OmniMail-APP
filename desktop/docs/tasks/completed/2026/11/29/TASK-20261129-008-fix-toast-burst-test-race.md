# TASK-20261129-008：修复通知突发队列单测在 Windows CI 高负载下的时钟竞态

- 状态：Completed
- 实现提交：`01e5ed7`
- 需求：PR #13 在 GitHub Actions `windows-latest` 并发执行 `go test ./...` 时，`TestToastBurstAndClear` 因 `30ms` 聚合窗口叠加 `time.Sleep(15ms)` 受 Windows 默认时钟中断粒度（`15.625ms`）及虚拟化调度抖动影响，偶发提前触发首封邮件单条通知。
- 范围：
  - 更新 `desktop/notify_queue_test.go`，将常规聚合窗口调整为 `120ms`，为防饥饿用例单独设置 `500ms` 窗口并直接确定性断言后续邮件入队前后 `deadline` 严格恒等，消除墙钟上限脆性；
  - 执行 `go test -count=5 -run TestToastBurstAndClear .` 与全量 `task verify` 验证通过后归档并推送至远端分支。

## 交付与验证

- 已更新 `desktop/notify_queue_test.go`（共 96 行，符合 `<= 200` 行规范），消除虚拟化高负载下的定时器竞态。
- 本地连续 5 轮 `TestToastBurstAndClear` 压测（`6.20s`）与全量 `task verify`（格式、Lint、类型检查、前端构建、154 项 Node 测试、16 项 Vitest 测试、Go vet、Go 全包测试与开发构建）均通过。
- 关联文档：[架构概览](../../../../../architecture/OVERVIEW.md)、[状态同步与合入任务](TASK-20261129-007-sync-current-plan-and-merge-dev.md)。
