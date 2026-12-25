# 修复旧预览版工作空间同步缺表

状态：Completed · 2026-12-21

## 需求与范围

v44 修复 `dirty` 缺列后，同步日志继续报 `no such table: answered_messages`。需要补齐旧预览版工作空间缺失的其他结构，使邮件入库与提醒、修复队列等功能恢复正常。

## 现状

对比本机真实工作空间与全新迁移工作空间，旧库除自动化结构外还缺少 `answered_messages`、`pending_html_repairs` 表，`reply_reminders` 缺少 `shown_at` 列，另缺 `idx_msg_folder_cursor`、`idx_msg_account_cursor`、`idx_outbox_message`、`idx_att_cache_hash`、`omni_draft` 索引及 `resolve_reply_reminder`、`omni_approval_invalidate` 等相关触发器。这些迁移版本在旧库中已登记，但结构由更早的预览版迁移生成。

## 实现与验证结果

- 抽出 `ensureMailWorkflowsSchema`（v29）、`ensureMailCountsSchema`（v31）、`ensureOmniRunsSchema`（v43）供原迁移与修复迁移复用；其中 v31 只在首次迁移时重置并回填文件夹计数，修复路径不改动现有计数。
- 新增 v45 迁移 `migratePreviewSchemaRepair`：补齐提醒与已回复表、`shown_at` 列、HTML 修复队列、缺失索引与触发器，并重跑自动化结构保障以安装 `answered_messages` 相关触发器。
- 新增 `TestPreviewSchemaRepairRestoresMailIngest`：构造缺表旧结构并复现 `no such table: answered_messages`，升级后确认表、列、索引、触发器补齐，验证已有提醒的显示时间默认为零。同步一封回复时，调用 `followup.ClearSyncedReply` 写入已回复记录并清除提醒，检查 HTML 修复队列可写、两封邮件的计数及数据库完整性。
- 更新既有升级测试的最大版本断言到 v45。
- 此前使用工作空间数据库副本执行升级并对比全新库结构：缺少的表、列、索引和触发器全部清零，仅保留无影响的旧预览版多余表 `automation_sync` 与多余列 `automation_context.applied`；邮件写入、已回复写入与待回复提醒均通过，原库未改动。
- `go test ./internal/storage -count=1` 通过；在 Node.js 22.19.0、pnpm 12.6.0 下执行 `task verify` 退出码 0，前端检查与测试、Go 检查与全量测试、开发构建均通过。

## 提交与复核

- 实现提交 `16f2f169`。前置修复见 [v44 自动化结构修复](TASK-20261221-002-fix-mail-sync-dirty-column.md)。
- 在原项目 `dev` 基线的隔离工作树中执行 `go test -count=1 ./internal/storage ./internal/followup ./internal/syncer` 和 `task verify` 均通过，包含两项旧库重开用例与开发构建。
- 本轮复核使用临时测试库。真实邮箱的手动同步仍待实机验证。
- 关联文档见 [桌面端架构](../../../../../architecture/OVERVIEW.md) 与 [测试指南](../../../../../development/TESTING.md)。
