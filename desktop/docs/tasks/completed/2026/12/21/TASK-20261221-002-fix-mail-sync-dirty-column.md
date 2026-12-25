# 修复邮箱账号同步失败

状态：Completed · 2026-12-21

## 需求与范围

用户反馈邮箱账号同步失败。日志显示所有文件夹在邮件入库时报 `SQL logic error: no such column: dirty (1)`，需要修复已有工作空间升级后的同步失败，不影响新工作空间。

## 现状

本机工作空间的 `automation_specs` 表缺少 `dirty` 列，且缺少 `automation_drafts`、`automation_sent_files`、`automation_rule_hits` 表；但 `schema_migrations` 已登记 v40。写入 `messages` 时触发 `automation_threshold_messages_insert`，其条件引用 `automation_specs.dirty`，导致每条邮件入库失败。该结构来自合并前的预览版自动化迁移。

## 实现与验证结果

- 将 v40 的自动化表、索引、规则命中初始化与触发器安装抽为 `ensureAutomationSchema`，供 v40 与修复迁移复用。
- 新增 v44 迁移 `migrateAutomationSchemaRepair`：已有 `automation_specs` 缺少 `dirty` 时追加 `INTEGER NOT NULL DEFAULT 1` 列，再补齐缺失表、索引、命中关联与触发器；重复启动幂等。
- 新增 `TestAutomationSchemaRepairRestoresMailIngest`：构造缺列旧结构并复现 `no such column: dirty`，升级后确认补列建表、邮件可写入、阈值任务会被重新标记，并通过外键与完整性检查。
- 更新既有升级测试的最大版本断言到 v44。
- 此前使用工作空间数据库副本执行升级验证，v44 成功应用，缺失结构补齐，邮件写入与完整性检查通过；原库未改动。
- `go test ./internal/storage -count=1` 通过；在 Node.js 22.19.0、pnpm 12.6.0 下执行 `task verify`，格式检查、前端检查与测试、Go 检查与全量测试、开发构建均通过。

## 提交与复核

- 实现提交 `5308b90d`。后续修复见 [v45 邮件同步结构修复](TASK-20261221-003-fix-mail-sync-preview-schema.md)。
- 在原项目 `dev` 基线的隔离工作树中执行 `go test -count=1 ./internal/storage ./internal/followup ./internal/syncer` 和 `task verify` 均通过，包含两项旧库重开用例与开发构建。
- 本轮复核使用临时测试库。真实邮箱的手动同步仍待实机验证。
- 关联文档见 [桌面端架构](../../../../../architecture/OVERVIEW.md) 与 [测试指南](../../../../../development/TESTING.md)。
