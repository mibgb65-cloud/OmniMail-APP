# TASK-20261208-001：支持批量导入本地邮件（.eml / .mbox）与纯本地归档账户

- 状态：Completed
- 关联 Issue：https://github.com/mibgb65-cloud/OmniMail-APP/issues/103
- 创建日期：2026-12-08
- 完成日期：2026-12-08
- 分支：`feat/issue-103-batch-mail-import`
- 实现提交：`7aa49e3`

## 原始需求

用户从 Foxmail 等客户端迁移时，本地存有上万封 `.eml`（或 `.mbox`）历史邮件，远端邮局只剩少量邮件，需要支持本地批量导入，并一次性完成后续增强：
1. `.eml` 多选文件与目录递归扫描导入；
2. `.mbox` 归档流式切分批量导入；
3. 子文件夹结构自动映射为本地标签，并支持统一附加自定义导入标签；
4. 纯本地离线归档账户（`provider = "local-archive"` / `protocol = "local"`），用于承接已注销或离职旧邮箱历史归档，不启动远端同步且仅本地只读发件隔离。

## 实际改动

### 1. 存储与账户层
- `desktop/internal/storage/mail_import_v22_migration.go` / `schema_core.go` / `db.go`：新增 Schema v22 迁移，将 `accounts.protocol` 约束扩展为 `('imap','jmap','local')`，并建立 `idx_msg_acc_raw_sha` 局部索引以加速无 `Message-ID` 老邮件去重。
- `desktop/internal/storage/cas.go` / `cas_gc.go`：加固 `PutRawEML` 与 `PutAttachment` 并发落盘临时文件命名与重命名竞争处理；附件缓存淘汰仅针对可从 `raw_blob_sha256` 或远端恢复的记录。
- `desktop/internal/accounts/local_archive.go` / `naming.go` / `repo.go` / `repo_stats.go`：支持创建纯本地归档账户（`protocol="local"`, `provider="local-archive"`, `send_mode="receive-only"`）。
- `desktop/internal/syncer/manager.go` / `full_sync_manager.go`：`StartAccount`、`TriggerSync`、全量历史同步自动跳过本地归档账户。
- `desktop/internal/outbox/drafts_helpers.go`：回复本地归档账户中的邮件时自动改选可用发件账户并解除身份锁定。

### 2. 批量导入引擎与服务层
- `desktop/internal/mailimport/`：新增完整导入引擎包（`types.go`, `scanner.go`, `mbox_reader.go`, `dedup.go`, `labels.go`, `prepare.go`, `prepare_helpers.go`, `writer.go`, `producer.go`, `pipeline_io.go`, `importer.go`, `manager.go`）：
  - 并发解析 Worker Pool + 单写协程 100 封/事务批量提交 SQLite（`messages` / `attachments` / `message_labels` / `messages_fts` / `message_chat_digests` / 批量去重 `RefreshThreadStats`）；
  - 预加载账户 `rfc_message_id` + `raw_blob_sha256` 内存集合实现跨 IMAP/重复导入幂等去重与断点续导；
  - 跳过自动回复、桌面弹窗通知与收件规则，支持随时取消与工作空间切换自动中止；
  - 支持 GBK/GB18030 邮件头与日期容错回退（`Date` → `Received` → 文件修改时间）。
- `desktop/services/mail_import.go` / `account_local_archive.go` / `mail_service.go` / `main.go`：暴露 Wails 绑定方法（文件/目录选择、扫描预览、启动/取消/查询/重置导入、导出失败清单、新建本地归档账户），推送 `omnimail:mail:import-progress` 与分批 `omnimail:mail:delta` 事件。

### 3. 前端交互与国际化
- 新增 `MailImportModal` 向导组件族（`MailImportModal.tsx`, `MailImportSourceSection.tsx`, `MailImportTargetSection.tsx`, `MailImportProgressSection.tsx`, `MailImportFooter.tsx`）及样式 `mail-import.css`。
- 新增 `mailImportApi.ts`、`useMailImportStore.ts`、`useAppAuxStores.ts`、`TopBarImportChip.tsx`、`StorageImportCard.tsx`、`SidebarAccountContextMenu.tsx`。
- 入口覆盖：设置 → 存储与数据、备份迁移弹窗、账户详情页、侧边栏账户右键菜单；支持后台运行与顶栏进度徽章唤回。
- 适配纯本地归档账户在账户列表、账户详情、侧边栏、发件人选择器中的展示与网络配置隐藏。
- 补全简体中文与英文双语词条（`i18n/zh/mailImport.ts`、`i18n/en/mailImport.ts`）。

## 验证结果

- `task format`：Go 与前端源码格式化通过。
- `task verify`：全量通过：
  - `bindings`：成功生成 Wails v3 TypeScript 绑定；
  - `format:check` & `frontend:lint`：0 错误；
  - `frontend:build`：TypeScript 严格类型检查与 Vite 构建通过；
  - `frontend:test`：Node 单测 181/181 通过（含新增 `tests/mail-import.test.mjs`），Vitest 55/55 文件（101/101 用例）通过；
  - `go:vet` & `go:test`：全量 Go 包单测通过（含新增 `internal/mailimport`、`internal/accounts/local_archive_test.go`、`internal/storage/mail_import_v22_migration_test.go`）；
  - `go:build`：Windows 桌面开发程序编译通过。
- 源码行数门禁：所有新增与修改的手写源码文件均严格 ≤ 200 行。

## 未验证事项

- 未实际启动桌面 GUI 执行人工点击实机验收。
- 未构建发布安装包。
