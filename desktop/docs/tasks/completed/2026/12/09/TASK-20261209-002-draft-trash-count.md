# TASK-20261209-002 修复草稿移至回收站后侧栏草稿计数残留与生命周期一致性（#118）

- **状态**：Completed
- **创建日期**：2026-12-09
- **完成日期**：2026-12-09
- **关联议题**：GitHub Issue #118（将唯一一封草稿移至回收站后，草稿箱列表为空，侧栏仍显示 1）

## 根因与实际改动

- **根因**：
  - 本地草稿保存时同时写入 `drafts` 表与 `messages` 镜像行（`id = 'draftmsg-' || drafts.id`，`folder = 'drafts'`）。
  - 右键「移至回收站」通过 `syncer.MoveFolderLocalAndQueue` 将镜像行 `messages.folder` 更新为 `'trash'`（保留 `drafts` 记录以支持恢复），列表 `search.ListMessages` 按 `messages.folder = 'drafts'` 过滤因而为空；但 `search.GetFolderCounts` 在汇总 `messages` 后又用 `SELECT COUNT(1) FROM drafts` 取较大值覆盖 `Counts["drafts"]`，导致草稿移出草稿箱、进入定时/待发队列或所属账户被移除时侧栏角标仍虚标残留。
- **方案与改动**：
  1. `desktop/internal/search/folder_counts.go`（及基准对照 `desktop/internal/chatview/bench_legacy_test.go`）：移除 `SELECT COUNT(1) FROM drafts` 覆盖逻辑，统一以 `messages` 表 `folder = 'drafts'` 聚合计数作为统一与单账户草稿数单一真源。
  2. `desktop/internal/outbox/drafts_helpers.go` 与 `drafts_mirror.go`：`GetDraft` 在镜像邮件存在且 `folder != 'drafts'` 时返回 `CodeNotFound`，防止已移入回收站的草稿被误唤起或发送；`ListDrafts` 仅返回镜像邮件位于 `folder = 'drafts'` 的活跃草稿；`upsertDraftPreviewMessage` 在冲突更新时同步修正 `threads.account_id`、`messages.folder = 'drafts'` 与 `snooze_until = 0`。
  3. `desktop/internal/syncer/imap_ops.go`、`imap_ops_snooze.go` 与 `desktop/internal/accounts/repo_write.go`：永久删除/清空回收站命中 `draftmsg-*` 时同事务清理 `draft_inline_images` 与 `drafts`；`Snooze` 到期唤醒 `draftmsg-*` 时恢复回 `drafts`（保持已读）而非 `inbox`；移除账户时同步清理该账户关联的 `draft_inline_images` 与 `drafts`。
  4. 前端写信与文件夹移动联动（`desktop/frontend/src/state/draftEviction.ts`、`useComposeStore.ts`、`useMailMutations.ts`、`MoveFolderModal.tsx`、`DangerConfirmModal.tsx`）：草稿被移出 `drafts`、永久删除或清空回收站时同步关闭活跃/最小化写信窗并取消待触发的 2s 防抖自动保存；`discardDraft` 异步等待后端 `DeleteDraft` 完成后再刷新列表；`MoveFolderModal` 对 `draftmsg-*` 本地草稿提供「草稿箱」恢复入口。
  5. 新增与扩展回归单测：`desktop/internal/search/folder_counts_test.go`、`desktop/internal/syncer/syncer_search_test.go`、`desktop/services/draft_trash_lifecycle_test.go`、`desktop/frontend/spec/draft-trash-lifecycle.spec.tsx`。

## 验证结果

- `wails3 generate bindings -ts -i -f "-tags=bindings" .`：通过（无绑定差异）
- `gofmt -l .` & `pnpm --dir desktop/frontend format:check`：通过
- `pnpm --dir desktop/frontend lint` & `pnpm --dir desktop/frontend build:dev`：通过
- `pnpm --dir desktop/frontend test`：188 项 Node 单测 + 59 个 Vitest 测试文件（111 项用例）全部通过
- `CGO_ENABLED=0 go vet ./...`、`go test ./...`、`go build` 及 `GOOS=darwin GOARCH=arm64 go vet -tags "production,purego" ./...`：全部通过
