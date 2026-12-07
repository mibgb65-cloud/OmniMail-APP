# TASK-20261207-010 修复冷启动开屏动画提前退幕与多邮箱全盘扫描慢加载

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 49）
- 原始需求：用户上传冷启动截图（开屏已消失、右侧阅读器已打开第 1 封邮件，但左栏/顶栏/列表仍显示 `暂未接入邮箱`、`邮箱账户 (0)`、`尚未接入任何邮箱` 并持续加载几秒），提问：「每次打开都要加载一会，好奇怪，那我的开屏动画是干什么的？」
- 范围：
  - Go 冷启动与 SQLite v21 覆盖索引：[desktop_service.go](../../../../../../desktop_service.go)、[storage_migration.go](../../../../../../storage_migration.go)、[storage_migration_test.go](../../../../../../storage_migration_test.go)、[account_size_cover_v21_migration.go](../../../../../../internal/storage/account_size_cover_v21_migration.go)、[schema_core.go](../../../../../../internal/storage/schema_core.go)、[db.go](../../../../../../internal/storage/db.go)、[repo.go](../../../../../../internal/accounts/repo.go)、[repo_stats.go](../../../../../../internal/accounts/repo_stats.go)、[repo_stats_test.go](../../../../../../internal/accounts/repo_stats_test.go)。
  - 前端开屏就绪门控与水合防误闪：[useLaunchSplash.ts](../../../../../../frontend/src/state/useLaunchSplash.ts)、[LaunchSplash.tsx](../../../../../../frontend/src/components/shell/LaunchSplash.tsx)、[App.tsx](../../../../../../frontend/src/App.tsx)、[useWorkspaceStore.ts](../../../../../../frontend/src/state/useWorkspaceStore.ts)、[useWorkspaceCollections.ts](../../../../../../frontend/src/state/useWorkspaceCollections.ts)、[useDesktopBridge.ts](../../../../../../frontend/src/state/useDesktopBridge.ts)、[useAppSwitchLifecycle.ts](../../../../../../frontend/src/state/useAppSwitchLifecycle.ts)、[useChatViewData.ts](../../../../../../frontend/src/state/useChatViewData.ts)、[mailListLoadingPolicy.ts](../../../../../../frontend/src/state/mailListLoadingPolicy.ts)、[syncChipModel.ts](../../../../../../frontend/src/state/syncChipModel.ts)、[MailListBody.tsx](../../../../../../frontend/src/components/mail/MailListBody.tsx)、[MailListPane.tsx](../../../../../../frontend/src/components/mail/MailListPane.tsx)、[MailReaderPane.tsx](../../../../../../frontend/src/components/mail/reader/MailReaderPane.tsx)、[ReaderSkeleton.tsx](../../../../../../frontend/src/components/mail/reader/ReaderSkeleton.tsx)、[SidebarAccountSection.tsx](../../../../../../frontend/src/components/shell/SidebarAccountSection.tsx)、[SidebarAccountSectionHeader.tsx](../../../../../../frontend/src/components/shell/SidebarAccountSectionHeader.tsx)、[TopBarSyncChip.tsx](../../../../../../frontend/src/components/shell/TopBarSyncChip.tsx)、[DataDirMigrateModal.tsx](../../../../../../frontend/src/components/overlays/DataDirMigrateModal.tsx)。
  - 单测与文档：[launch-splash-readiness.spec.tsx](../../../../../../frontend/spec/launch-splash-readiness.spec.tsx)、[mail-list-loading-state.test.mjs](../../../../../../frontend/tests/mail-list-loading-state.test.mjs)、[OVERVIEW.md](../../../../../architecture/OVERVIEW.md)。

## 根因总结

1. **`GetBootstrapState` 同步递归遍历整个 `Data` 目录**：冷启动首次调用 `GetBootstrapState()` 时执行了 `computeDirSize(boot.DataDir)`（递归遍历所有空间成千上万个 `.eml.zst` 与附件 CAS 文件），在多账号海量邮件库下阻塞数秒，导致后续 `refreshProfilesAndAccounts()` 迟迟无法开始。
2. **`accounts.List` 与 15 个并发 `SyncWorker` 触发 SQLite 正文溢出页风暴**：`ResolveEndpointConfig` -> `GetByID` 原先调用全量 `accounts.List`，而 `accounts.List` 中 `SUM(m.size_bytes)` 缺少覆盖索引且 `size_bytes` 位于 `body_text` / `body_html_sanitized` 大字段之后，导致冷启动并发穿透上万封邮件溢出页；同时前端还将 `listContacts` 等非首屏查询与 `listAccounts` 绑定在同一 `Promise.all` 中阻塞提交。
3. **开屏动画未绑定首屏真实就绪态，且未注水前误判为「0 邮箱空态」**：`useLaunchSplash` 仅按固定 `850ms` 定时器提前退幕，未等待 `bootstrapReady`、`accountsHydrated` 与首屏列表加载完成；而 `mailStore.listMessages` 走索引秒回后，右侧已显示邮件，左栏、顶栏与列表却因 `accounts.length === 0` 误闪数秒「暂未接入邮箱 / 尚未接入任何邮箱」。

## 实际改动

1. **后端冷启动毫秒级化（零全目录 `WalkDir` + SQLite v21 覆盖索引）**：
   - `GetBootstrapState()` 改用 `getBootstrapStorageInfo()`（仅做 O(1) 卷可用空间查询，跳过 `computeDirSize`），迁移数据目录弹窗打开时再按需调用 `refreshStorage()` 精确统计体积。
   - 新增 SQLite v21 迁移建立 `idx_msg_acc_size_cover` 与 `idx_att_msg_ready_size` 覆盖索引；`accounts.List` 升级为单次覆盖索引 `GROUP BY` 聚合，`ResolveEndpointForProxy` / `GetByID` 改为按主键单账号查询，消除启动期 `N×M` 溢出页扫描。
   - `useWorkspaceStore` 优先提交 `[getAppSettings, listAccounts]`，联系人/黑名单/规则改为后台非阻塞水合。
2. **开屏动画与首屏数据同步揭幕 + 全链路零空态误闪**：
   - `useLaunchSplash` 同时等待 `850ms` 最小动效时长与 `bootstrapReady && accountsHydrated && primaryListReady`（含 `4000ms` 安全上限兜底），动态展示真实账户数与真实版本号，开屏退幕即直接呈现完整就绪的收件箱。
   - 顶栏同步胶囊、侧栏邮箱分组、邮件列表与阅读区统一接入 `accountsHydrated` 门控，冷启动或切换本地空间水合期间展示加载态/骨架屏，彻底杜绝误闪「尚未接入任何邮箱」。

## 验证结果

- 新增 `repo_stats_test.go`（含 `EXPLAIN QUERY PLAN` 覆盖索引断言）、`storage_migration_test.go`、`launch-splash-readiness.spec.tsx` 与 `mail-list-loading-state.test.mjs` 全部通过。
- 执行 `task format` 与 `task verify` 全链路校验通过，所有手写源码文件严格控制在 `<= 200` 行以内。
