# 实现邮件全量历史拉取与对话视图按联系人定向补全

- 状态：Completed（实现提交 `ddd9da2`，自动化验证与跨平台交叉编译全部通过，通过 PR 合入 `dev`）
- 原始需求：[Issue #48](https://github.com/mibgb65-cloud/OmniMail-APP/issues/48)（`[Feature] 希望支持邮件全量拉取` / 「保证聊天记录的完整」）。
- 范围：
  - 扩展离线历史窗口至 `0（全部历史）| 30 | 90 | 180 | 365` 并打通设置页与后端账号同步联动。
  - SQLite v14 `full_sync_jobs` 持久化表与跨重启/切空间断点续拉恢复。
  - 独立 2 槽并发的后台低优先级 IMAP / JMAP 全量调度器、512 MiB 磁盘余量保护、静默入库与 `omnimail:sync:full-progress` 实时进度推送。
  - 对话视图历史完整度检测与按联系人（含别名、群聊外部参与者）定向回溯，不污染 `remote_mailboxes.oldest_uid` 连续游标。
  - 设置页、账号详情、顶栏同步浮层与对话流顶部完整度提示横幅四处双语交互。

## 实际改动

- **存储迁移与离线窗口配置**：
  - 新增 [full_sync_migration.go](../../../../desktop/internal/storage/full_sync_migration.go) 与 [db.go](../../../../desktop/internal/storage/db.go) SQLite v14 迁移，建立 `full_sync_jobs` 表持久化各账号全量状态、是否含垃圾箱/废纸篓、计数与脱敏错误信息。
  - 更新 [defaults.go](../../../../desktop/internal/config/defaults.go)、[profiles_store.go](../../../../desktop/internal/config/profiles_store.go)、[repo_write.go](../../../../desktop/internal/accounts/repo_write.go) 与 [manager_settings.go](../../../../desktop/internal/syncer/manager_settings.go)，合法化 `0 | 30 | 90 | 180 | 365`，在修改全局离线窗口时同步写回账号 `offline_window_days`，并在设为 `0` 时自动触发后台全量拉取。
- **后台全量调度器与联系人定向回溯**：
  - 新增 [full_sync_store.go](../../../../desktop/internal/syncer/full_sync_store.go)、[full_sync_manager.go](../../../../desktop/internal/syncer/full_sync_manager.go)、[full_sync_runner.go](../../../../desktop/internal/syncer/full_sync_runner.go) 与 [full_sync.go](../../../../desktop/internal/events/full_sync.go)，按 `inbox → sent → archive → drafts`（可选追加 `spam → trash`）顺序低优先级分批回填 IMAP / JMAP 历史邮件，复用 `IngestSourceBackfill` 静默入库，并在 [account_full_sync.go](../../../../desktop/services/account_full_sync.go) 暴露 `GetFullSyncStates`、`StartFullHistorySync`、`PauseFullHistorySync`、`CancelFullHistorySync`。
  - 新增 [history_completeness.go](../../../../desktop/internal/chatview/history_completeness.go)、[backfill_contact.go](../../../../desktop/internal/syncer/backfill_contact.go)、[backfill_contact_helpers.go](../../../../desktop/internal/syncer/backfill_contact_helpers.go) 与 [mail_backfill.go](../../../../desktop/services/mail_backfill.go)，为 `ChatConversationDetailDTO` 补充 `HistoryIncomplete` / `RemoteRemaining` / `HistoryAccountIDs`，并通过 IMAP `UID SEARCH`（`FROM`/`TO`/`CC` 去重）及 JMAP 过滤查询拉取缺失往来而不改写 `oldest_uid`。
- **前端状态、入口组件与双语词条**：
  - 新增 [useFullSyncStore.ts](../../../../desktop/frontend/src/state/useFullSyncStore.ts)、[FullHistorySyncCard.tsx](../../../../desktop/frontend/src/components/settings/FullHistorySyncCard.tsx)、[FullSyncPopoverSection.tsx](../../../../desktop/frontend/src/components/shell/FullSyncPopoverSection.tsx)、[ChatHistoryCompletenessBar.tsx](../../../../desktop/frontend/src/components/mail/chat/ChatHistoryCompletenessBar.tsx)、[full-sync.css](../../../../desktop/frontend/src/styles/full-sync.css) 及中英词条（[zh/fullSync.ts](../../../../desktop/frontend/src/i18n/zh/fullSync.ts)、[en/fullSync.ts](../../../../desktop/frontend/src/i18n/en/fullSync.ts)），接入设置同步页、账号详情页、顶栏同步浮层与对话流顶部，并为 QQ / 网易邮箱提供网页端 IMAP 收取范围提示。

## 实际验证

- `task verify` 全量通过：Wails v3 绑定生成、`gofmt`、Prettier、ESLint（0 errors）、TypeScript 类型检查与 Vite 构建、170 项 Node 测试、22 个测试文件共 44 项 Vitest 测试（含新增 [fullSyncDisplay.spec.ts](../../../../desktop/frontend/src/utils/fullSyncDisplay.spec.ts) 与 [full-history-sync.spec.tsx](../../../../desktop/frontend/spec/full-history-sync.spec.tsx)）、`go vet`、全量 27 个 Go 包单测（含新增 v14 迁移、全量调度器/联系人回溯、对话完整度与配置校验单测）以及 `bin/omnimail.exe` 构建。
- macOS 纯 Go 交叉编译通过：`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go vet -tags purego ./...` 与 `go build -tags purego` 均退出 0。
- 单文件行数核查：本次涉及的全部 61 个手写前后端源码与测试文件均控制在 `<= 200` 行以内。
- **未验证事项**：未启动桌面 GUI，未在真实第三方超大规模（数万封级）在线 IMAP / JMAP 邮箱上做长时实测观察。

关联：[产品范围](../../../product/PRD.md) · [架构概览](../../../architecture/OVERVIEW.md) · [当前状态](../../../plans/CURRENT.md)
