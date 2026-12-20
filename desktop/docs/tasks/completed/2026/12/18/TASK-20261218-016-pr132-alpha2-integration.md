# TASK-20261218-016 PR #132 第二轮整合与 Windows x64 Alpha.2

- 状态为 Completed，创建于 2026-12-18。未提交，未发布。
- 原始需求为保留核准的 [PR #132](https://github.com/mibgb65-cloud/OmniMail-APP/pull/132) 历史和新版能力，修复第二轮评估问题，恢复 Alpha.1 体验，经验证、独立复审后交付本地 `v0.1.0-alpha.2`。
- 后续所有步骤只在 `<integration-worktree>` 的 `integration/pr-132-v2` 继续。先核对路径、分支、HEAD 和已有改动，保留前序步骤未提交及未跟踪文件。不要重建、重置或清理工作树。
- 禁止提交、推送、打标签、发布、改远端或发消息。不得安装或启动桌面程序。仅用临时目录、合成库、模拟服务和浏览器测试数据，隔离真实用户配置、凭据和邮箱，不操作外部邮件。用户体验后再决定是否推送分支并向 dev 提 PR。
- 依据 `AGENTS.md`、`desktop/docs/` 下的 `product/PRD.md`、`architecture/OVERVIEW.md`、`plans/CURRENT.md`、`tasks/README.md`、`development/GIT_WORKFLOW.md`。手写源码每文件不超过 200 行，中文记录，UTF-8 无 BOM。按实际变更同步受影响文档，全部完成后补齐验证与限制，归档到 `desktop/docs/tasks/completed/2026/12/18/`。

## 第一步核对结果

| 对象 | 固定提交与实际状态 |
| --- | --- |
| 目标 dev | `ae3e75f9fbeafd1e0b648297f5418970c9af0354`，GitHub dev、PR base、本地 `origin/dev` 一致。本地 `dev` 停在 `71ca68b394c320effa8e4f27be88df7708977c87`，未使用或更新 |
| 核准 PR 头 | `3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`，GitHub #132 head 与本地 `origin/pr-132-latest` 一致。交接后即使引用移动也不引入新提交 |
| Alpha.1 旧头 | `6019154b02f28ea27bcbe6be178e9a74c907007c`，对应只读树的 `MERGE_HEAD`，该树 HEAD 仍为指定 dev |
| 专属树 | 初始 `kettu/windows-x64-v010alpha2-mibg` 指向 `5538fb745e5d3cf5c80aa2a81d38e584d2bea1b5`，无改动或忽略文件。原分支保留，目标分支此前不存在 |

`git merge-base` 确认指定 dev 与旧头均为核准 PR 头的祖先，`1e2ae51` 已合入指定 dev。直接用完整 PR SHA 执行 `git switch --no-track -c integration/pr-132-v2` 创建分支，切换后 HEAD 与核准头相同且工作树干净，无需二次合并、变基或压缩历史。

- dev 到核准头共 77 个提交，1,435 个文件，增加 66,902 行、删除 17,761 行。1,433 个文件在桌面端，其余为 PR 已有的 `.oil-ui/.gitignore` 和一份 Android 任务文档。
- 旧头到核准头共 58 个提交，1,183 个文件，增加 60,502 行、删除 11,172 行。扣除 dev 已有的 12 个提交后，独立增量为 46 个（45 个非合并提交和 1 个合并提交）。
- 主树 `<main-worktree>` 有未提交 Android 改动。三棵树共享 Git 对象库，各自使用独立目录、HEAD 和索引。主树和 Alpha.1 仅做只读核对。

## Alpha.1 参照与实现取舍

只读根目录为 `<alpha1-worktree>`。已查阅其 `desktop/docs/tasks/completed/2026/12/17/TASK-20261217-001-pr132-alpha-integration.md`，并核对暂存差异、工作文件和未跟踪清单。相对 HEAD 有 628 个暂存文件，另有 68 个文件存在未暂存差异（两类有重叠）、29 个未跟踪文件，无未解决冲突。只看 HEAD 或旧头都会漏掉修复。

以新版实现为准，逐项移植行为和补回测试，禁止覆盖整文件或修改参照树。旧暂存区的 `QuickReplyBox.tsx` 已保留发送校验，工作文件中的 `vcard.go`、`manager_settings.go`、`calendar_reminders.go` 和顶栏、头像、灯箱有额外修复，`internal/groupname/groupname.go`、迁移测试、主题竞态测试等仍未跟踪。旧版仅到 v25，需另行兼容新版备份、增量同步和重复日程。

## 风险、实施顺序与回归矩阵

以下为源码核对和待验证项，尚未在本树执行功能测试。路径相对 `desktop/`。

| 风险与现状 | 方案及验收用例 |
| --- | --- |
| 263 目录协议使用固定密钥，`services/contact_service.go` 注入 `FetchEADirectory` | 阻断手动刷新、账户变动、打开空间和后台定时路径，在读取凭据和拨号前拒绝。模拟调用断言零外联，前端及双语说明一致。保留本机选人、正常邮箱和独立加密同步 |
| `ExportVCardContent` 先经 `ListContacts` 限制 500 人再筛 ID | 导出与列表分页分离。合成 505 人，全量得到 505 张卡，单选第 500 条之后的 ID 也正确，列表边界不变 |
| 导入使用 `os.ReadFile`，邮箱仅检查是否含 `@`，异常卡可能污染全本 | 实际读取限量，检查 10 MiB 边界、UTF-8/BOM、折行、缺尾、非法邮箱、超长字段、控制字符、组数、电话 URI 和转义往返。验证坏卡不落库，已有异常数据不拖垮正常联系人备份和同步，无静默丢失 |
| `contact_groups_v25.go` 按原串回填，`backup/snapshot.go` 和 `backup/sync_merge.go` 均限制 80 字符 | 统一 Unicode 大小写等价判断及规范显示名，分开校验新输入与历史值。新建 81 字符组仍拒绝，旧 81 字符组、空组、成员和别名在编辑其他组、保存、导入、备份恢复和增量同步后保留。覆盖仅改大小写、筛选、移除、删除及重开无幽灵组 |
| `migration_tail.go` 跳过已执行版本，仅改 v25 无法覆盖已有库 | 分别构造 v23、符合 Alpha.1 实际结构和迁移记录的 v25、已有同步状态的 v36，升级到最终架构后关闭再开。核对版本只执行一次、分组去重、日程完成态、草稿、目录计数、自动化、联系人及同步游标和待确认批次，无重复或丢失。不得直接打开真实库 |
| `themeStorage.ts` 延迟调用和 `ProfileService.UpdateAppSettings` 缺少来源空间 | 从发起端到 Go 校验空间，覆盖延迟保存、动画回调、系统主题和快速 A→B 切换。A 的迟到请求不得改 B 的数据、外观或清空 B 待保存补丁 |
| `calendar_reminders.go` 与 `calendar_schedule_reminders.go` 两条领取路径均缺完成过滤 | 普通与重复日程完成后均不提醒，恢复后按规则逐场去重。核对全天、取消、未发送及同 UID 跨账户定位，保留新版实例选择 |
| 顶栏、空间个性化、灯箱和大列表体验 | 恢复主题及语言快捷操作、空间颜色徽标、灯箱缩略图及透明图底板，保留新版同步、导入、更新、智能体入口和图片操作。合成千人列表核对滚动、跨窗口选择与全选。浏览器检查宽窄屏、明暗和双语 |
| 新旧功能交叉 | 保留上游 #122–126 行为，回归收件人和密送、快速回复校验、草稿移除与首次加载、附件拖放和 AI 锁。检查新版选人、读写与缩放、附件预览、目录规则、PST 和自动化，不执行真实上传、发送或外部任务 |

## 验证与交付

从专属树根目录执行，按阶段记录实际结果。已核对 `Taskfile.yml`、前端脚本及 Windows 打包脚本。根 `.nvmrc` 为 `22.19.0`，前端指定 `pnpm@12.6.0`，初查 `desktop/.nvmrc` 不存在。若子目录工具链不匹配，仅在目标仍不存在时原样复制根文件，记录哈希，在验证和打包后仅清理本次创建且内容未变的副本，不改全局设置。

```powershell
git rev-parse --show-toplevel
git status --short --branch --untracked-files=all
git rev-parse HEAD
git merge-base --is-ancestor ae3e75f9fbeafd1e0b648297f5418970c9af0354 HEAD
git rev-list --count HEAD --not ae3e75f9fbeafd1e0b648297f5418970c9af0354 6019154b02f28ea27bcbe6be178e9a74c907007c
git diff --check HEAD
Push-Location desktop
try {
    node --version
    pnpm --version
    go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services
    go test -count=1 . -run Calendar
} finally { Pop-Location }
task bindings
pnpm --dir desktop/frontend test
task verify
```

检查所有新增和修改的手写源码行数，含未跟踪文件。根 `task verify` 通过后独立复审未提交的完整改动，若返工则复验。仅在复审通过后执行下列本地打包与静态核验，先确认不会覆盖已有产物。

```powershell
task package:windows:alpha VERSION=v0.1.0-alpha.2
$release = 'dist/release/v0.1.0-alpha.2'
$installer = Join-Path $release 'OmniMail-windows-Setup-v0.1.0.alpha.2.exe'
Get-FileHash -Algorithm SHA256 -LiteralPath $installer
Get-Content -LiteralPath (Join-Path $release 'SHA256SUMS.txt')
(Get-Item -LiteralPath $installer).VersionInfo
Get-AuthenticodeSignature -LiteralPath $installer
```

核对 Windows 主程序为 amd64、Alpha 渠道、版本、安装包大小、签名信任状态和清单哈希。交付时说明安装路径及数据共用风险、备份建议和未实测范围。保留本树与产物，等待体验反馈。

## 第二步：通讯录安全与迁移兼容（后端）

- 工作树与分支保持 `<integration-worktree>`、`integration/pr-132-v2`、HEAD `3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`；未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。

### 263 企业目录联网路径封停

- 移除不安全协议实现：删除 `internal/contacts/enterprise/eaprotocol.go`、`eaprotocol_decode.go`、`eaprotocol_test.go`、`parse.go`、`vendorxml.go`、`vendorxml_test.go`，不再包含固定 AES 口令 `eaProtocolKey`、`FetchEADirectory` 或任何 263EA 网络/解压解码调用。
- 保留本地缓存：`enterprise_directory`、`enterprise_members` 表结构及 `Load`/`Suggest`/`Replace` 本地读写保留；`GetEnterpriseDirectory`、`SuggestEnterpriseRecipients` 继续读取缓存并过滤拦截项。
- 入口封停：
  - 自动：`directorySync.OnSessionOpened`/`OnSessionClosing`/`OnSettingsChanged` 改为空实现，不再启动后台定时任务。
  - 手动：`SyncEnterpriseDirectory` 经空间与邮箱校验后调用 `refresh`，直接返回 `enterprise.ErrDirectoryDisabled`（“为保护账号凭据，263 企业通讯录联网同步已停用；已缓存的本地目录仍可查看。”）。
  - 账户接入/刷新：`AccountService.refreshDirectory` 与 `AddAccount`/`UpdateAccount` 路径调用同一 `refresh`，在读取 `sess.Vault` 和拨号前返回停用错误；不再注入 `fetch` 回调。
- 普通邮箱登录与独立 IMAP 联系人同步保持不变：`AttachDirectorySync` 仍绑定 `tokenMgr` 与 `contactAutoSync`，`contacts/backup` 的同步逻辑未依赖企业目录。
- 回归：`services/contact_account_test.go` 将 `sess.Vault` 置空后验证自动钩子、手动刷新、账户刷新入口均返回停用错误且不触发凭据读取或 panic，缓存目录与联想保持可用；`services/contact_enterprise_test.go` 改为本地写入缓存验证空间隔离、锁定守卫、密送草稿和停用错误；`internal/contacts/enterprise/repository_test.go` 原有缓存替换/回滚/查询测试继续通过。

### vCard、导出、分组与备份/同步兼容

- 移植 Alpha.1 修复：
  - 新增 `internal/groupname`（`Canonical`/`Valid`/`ValidStored`/`Same`/`Index`/`Dedupe`/`Resolve`，Unicode 大小写折叠，新输入 ≤80 字符，历史超长分组保留）与 `internal/contactval`（严格新输入邮箱校验 `NormalizeEmail`，历史异常邮箱/文本的 `ValidStoredAddress`/`ValidStoredText`）。
  - `internal/contacts/group_canonical.go`、`group_normalize.go`、`groups.go`、`group_members.go`、`repo.go`、`repo_save.go`：分组目录/成员/保存/编辑统一规范名与大小写去重，`EditGroup` 事务前规范化存量别名，重命名/删除不残留幽灵组；`ListContacts`/`SuggestRecipients` 输出规范分组名；`SaveContact` 使用严格邮箱校验并规范化分组。
  - `internal/contacts/vcard.go`、`vcard_fields.go`、`vcard_import.go`：实际读取上限 10 MiB（`services/contact_service.go` 新增 `readVCardFile` 使用 `io.LimitReader`），校验 UTF-8/BOM、CRLF/裸 CR/折行、字段长度、控制字符、邮箱格式、分组数量（32）、电话 URI 与转义往返；坏卡跳过不落库；导出改用 `listContacts(..., -1)` 解除 500 人截断并保留指定 ID 过滤。
- 新版备份与增量同步适配：
  - `internal/contacts/backup/snapshot.go`：快照读取按 `groupname.Dedupe/Resolve` 规范化分组并容忍无效 `groups_json`（保留联系人内容，不令整本备份失败）；校验区分历史数据，允许旧异常邮箱、超长字段、控制字符和 81 字符分组，仍限制总大小、人数、组数、NUL 和结构完整性。
  - `merge.go`、`sync_merge.go`、`sync_groups.go`、`sync_model.go`、`sync_write.go`：备份恢复与增量同步按 Unicode 大小写折叠匹配/删除/去重分组，保留旧长分组、空组、成员和备用邮箱；恢复时保留本机备注/资料并兼容已有异常 `groups_json`；同步删除分组时大小写不敏感清理；提交失败事务回滚且游标不推进。
- 后续迁移：
  - 新增 SQLite v37 `internal/storage/contact_groups_v37.go`（`contactGroupsNormalizeVersion = 37`，接入 `migration_tail.go`），为已执行 v25/v36 的空间合并 `contact_groups` 与联系人 `groups_json` 的大小写别名，保留历史超长分组、空组、成员关系和异常原始字段，不重复写入已删除的预设组；v25 迁移同步改为基于 `groupname` 去重并保留旧长分组。
  - v37 不改写 `contact_sync` 游标、状态与待确认批次；规范化触发的 v36 触发器会标记待同步，账户删除仍级联清理同步状态与企业目录缓存。

### 测试与核验

- 新增/更新回归测试：
  - `internal/contacts/group_import_test.go`、`group_legacy_long_test.go`、`group_migration_ops_test.go`、`vcard_export_test.go`、`vcard_field_boundary_test.go`：大小写去重/重命名/移除/删除/重开无幽灵组、旧 81 字符分组跨迁移/编辑/保存/vCard 更新/重开保留、新建超长拒绝、505 人全量与指定 ID 导出且列表仍 500、异常 vCard 字段边界与电话/备注往返。
  - `internal/contacts/backup/legacy_fixture_test.go`、`legacy_backup_test.go`、`legacy_sync_test.go`：合成旧异常联系人（非法邮箱、超长字段、控制字符、81 字符分组、大小写别名、未知分组、无效 `groups_json`）可加密备份/恢复往返与幂等合并，跨设备新增/删除收敛，损坏批次失败后游标不变并可重试，提交失败事务回滚后可重试。
  - `internal/storage/calendar_contact_migration_test.go`、`contact_groups_v37_test.go`、`contact_groups_v37_fixture_test.go`：v23→v24/v25/v37 升级与重开；已执行 v25 的空间补跑 v36/v37；已执行 v25/v36 且带同步游标/状态/待确认批次与企业目录缓存的空间升级 v37 与重开；核对迁移仅执行一次、`PRAGMA foreign_key_check` 无异常、`PRAGMA integrity_check = ok`、触发器存在与账户删除级联。
  - `services/contact_vcard_read_test.go`、`contact_account_test.go`、`contact_enterprise_test.go`：有上限文件读取、目录停用入口与缓存保留、独立同步接入。
- 实际执行结果（`desktop/` 下）：
  - `gofmt -l internal services` 无输出；`git diff --check HEAD` 通过；全部新增/修改 Go 文件均 ≤200 行。
  - `go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer` 全部通过。
  - `go test -count=1 ./internal/... ./services` 全部包通过（含 `contacts`、`contacts/backup`、`contacts/enterprise`、`storage`、`profilemgr`、`syncer`、`services`）。
  - `go vet ./internal/... ./services` 无输出。
  - `go test -tags bindings -count=1 .` 通过（根包在未构建 `frontend/dist` 时以 bindings 标签验证编译与测试）。
  - 未执行根目录 `task verify`（本步仅后端；前端依赖未安装，根包嵌入 `frontend/dist` 尚未构建，留待整合验证步骤）。

### 前端需要适配的契约

- `ContactService.SyncEnterpriseDirectory` 现在在校验工作空间/邮箱后始终返回 `ErrDirectoryDisabled` 中文错误，不读取凭据、不发起网络请求；`GetEnterpriseDirectory` 与 `SuggestEnterpriseRecipients` 继续返回本地缓存并保持原签名。
- 前端现有 `useDirectory` 在缓存缺失或超过 1 小时会自动调用 `sync`，`DirectoryToolbar` 仍显示刷新按钮；适配时应跳过自动刷新、隐藏或禁用刷新按钮并展示停用说明，同时保留缓存名单与本地联想。`useDirectory.ts`、`enterpriseDirectory.ts` 目前未改动，留给后续桌面交互步骤处理。
- vCard 导入失败（超 10 MiB、非法 UTF-8、不存在的目标分组）返回 `apperr.CodeInvalidInput`；单张异常卡片计入 `Skipped` 而不返回错误。保存联系人非法邮箱返回 `apperr.CodeInvalidInput`（“请输入有效的联系人邮箱地址”），新建超长/非法分组返回“分组名称需为 1 至 80 个字符”。
- 备份/恢复继续使用原签名与 8 MiB 上限；旧异常数据不再导致整本备份/同步报错。前端无需更改调用参数，但可继续显示既有错误提示。

## 第三步：恢复桌面交互与工作空间隔离

- 工作树仍为 `<integration-worktree>`、分支 `integration/pr-132-v2`、HEAD `3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`；保留前序未提交与未跟踪成果，未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱、配置或外部邮件操作。

### 工作空间延迟保存与主题过渡隔离

- 后端：`internal/profilemgr/manager_settings.go` 新增 `UpdateAppSettingsForProfile(profileID, patch)`，在写入前核对活动空间 ID，不匹配返回“活动空间已切换，请重新打开设置”；`services/profile_service.go` 的 `UpdateAppSettings(profileID, patch)` 改为调用该方法并保留 AI 字段拒绝规则。新增 `internal/profilemgr/manager_settings_test.go` 验证切换空间、切回后旧空间迟到请求均不修改当前空间设置。
- 前端：`profileApi.updateAppSettings(profileId, patch)` 及 `AiConsentModal`、`AiSettingsTab`、`OAuthClientIdCard`、`PrivacyTab`、`SyncTab`、`TranslationSettingsTab`、`useAgentConfigActions` 全部传入当前空间；浏览器模拟状态拆出 `profileBrowserState.ts` 并拒绝非活动空间写入。`themeStorage.scheduleSettingsPersist` 绑定发起空间，跨空间丢弃旧补丁且迟到定时器不覆盖新空间本地外观；`themeTransition` 拆出 `themeTransitionState.ts`，`useWorkspaceThemeSettings` 按空间取消旧过渡、同步新空间 DOM、拦截旧系统主题与动画收尾回调，并同步活动空间供延迟保存核对；`useWorkspaceStore` 拆出 `useManualSyncCounter.ts`。新增 `spec/settings-space-persist.spec.tsx`、`spec/theme-space-race.spec.tsx`、`spec/themeRaceHarness.tsx`。

### 日程提醒与同 UID 跨邮箱定位

- 后端：`calendar_reminders.go` 的普通日程领取与 `calendar_schedule_reminders.go` 的重复日程领取均增加 `completed_at=0` 过滤。`calendar_reminders_test.go`、`calendar_schedule_reminders_test.go` 增加已完成不提醒、恢复为未完成后按原窗口提醒一次的回归用例。
- 前端：`calendarEvents.ts` 新增 `resolveCalendarActive`，目标同时带账户 ID 与 UID 时只匹配同账户+UID，并在日期范围内优先当日实例；`CalendarWorkspace` 传入完整目标，`CalendarCountdown`、`useAiScheduleController`、`AiScheduleSuggestionCard`、`ReaderCalendarCard`、`ChatBubbleCard` 传递账户 ID。新增 `spec/calendar-account-selection.spec.tsx`。

### 顶栏、空间头像、灯箱与大列表

- 顶栏恢复界面语言快捷切换（宽屏显示，≤1024px 隐藏）、浅色/暗色主题分段滑块和设置入口，保留新版侧栏折叠、同步/导入/更新/智能体入口；`WindowControls` 交互区域排除主题分段。补齐 `commonAndShell`、`imageLightbox`、`enterprise` 中英文词条。
- 工作空间头像按空间颜色和徽标显示，保留账户数、锁定与当前态；`ProfileSwitcherCard`、`ProfileSwitchList`、`SpaceChoice` 同步传入颜色与徽标。
- 图片灯箱恢复多图缩略条、棋盘格/浅灰/纯黑底板切换、透明图与浅色 Logo 自动底板推荐及提示、画布明暗令牌；拆出 `imageSurfaceTypes.ts`、`imageSurfaceAnalysis.ts`、`imageSurfacePresentation.ts`，保留新版滚轮缩放、平移、旋转、复制和保存，`tests/image-lightbox.test.mjs` 更新并通过。
- 联系人列表与分组成员列表按固定行高窗口化渲染（`useVirtualRows`、`ContactTableRow`），支持滚动、跨窗口选择与全选；分组统计、筛选、成员候选、浏览器模拟编辑与重命名/删除筛选统一 Unicode 大小写折叠。新增 `spec/contacts-virtual-list.spec.tsx`、`spec/group-members-virtual-list.spec.tsx`、`spec/contact-groups-case.spec.tsx`，并补入 `spec/compose-lazy-first-load.spec.tsx` 验证富文本首次加载与草稿切换。

### 263 企业目录界面适配

- `useDirectory` 只读取 `GetEnterpriseDirectory` 本地缓存，不再自动调用 `SyncEnterpriseDirectory`；`DirectoryToolbar` 隐藏刷新按钮，在联网来源持续提示停用说明（“为保护账号凭据，263 企业通讯录联网同步已停用；已缓存的本地目录仍可查看。”），保留更新时间、缓存成员和“本机通讯录/联系人分组”来源；无缓存时提示联网同步已停用且暂无缓存成员。
- `spec/enterprise-directory.spec.tsx` 更新为验证停用提示、无刷新按钮、不触发同步且仍可写邮件；新增 `spec/enterprise-directory-local.spec.tsx` 验证缓存目录与本机通讯录切换、选人及零同步。`enterpriseDirectory.ts` 与 `SuggestEnterpriseRecipients` 联想路径保持不变。

### 文档同步

- 更新 `docs/architecture/OVERVIEW.md`、`docs/development/ENTERPRISE_DIRECTORY.md`、`docs/product/PRD.md`、`docs/product/calendar.md`、`docs/plans/CURRENT.md`，同步工作空间隔离、已完成日程提醒、同 UID 定位、顶栏/空间头像/灯箱/虚拟列表体验及 263 目录界面停用说明。

### 验证结果

- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全部修改/新增手写源码（含 CSS/测试）均 ≤200 行。
- 前端格式与 Lint：`pnpm --dir desktop/frontend format:check` 通过；`pnpm --dir desktop/frontend lint` 通过；`pnpm --dir desktop/frontend typecheck` 通过。
- 完整前端测试：`pnpm --dir desktop/frontend test` 通过（Node 193 项、Vitest 98 文件 209 项）；定向新增/更新用例 13 文件 22 项通过。
- 后端定向：`go test -count=1 ./internal/profilemgr ./services -run "UpdateAppSettings|Profile|Calendar"` 通过；`task bindings` 生成 264 方法绑定，`ProfileService.UpdateAppSettings(profileID, patch)` 已更新。
- 根目录 `task verify` 退出码 0（setup、bindings、format:check、frontend:lint、frontend:build、frontend:test、go:vet、go:test 全部包、go:build）。首次 `task verify` 在 setup 阶段因任务环境 Node 下无 pnpm 失败；确认根 `.nvmrc` 为 `22.19.0` 后，仅在 `desktop/.nvmrc` 不存在时原样复制根文件（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证通过后核对哈希一致并已删除该临时副本，未改全局配置。
- 浏览器隔离预览：仅用 Vite 本地开发服务器 `http://127.0.0.1:9245/`（浏览器模拟数据，未启动桌面程序，预览后已停止且端口释放）。1440×900 宽屏确认语言按钮、主题分段与设置入口存在；切换英文后导航与顶栏文案更新；切换暗色后 `data-theme`/`colorScheme` 为 `dark`，切回浅色与中文恢复 `light`/`zh-CN`；空间头像显示颜色 `rgb(20, 30, 46)` 与徽标（中文“个”、英文“P”）；联系人页渲染 8 行、行高 58px 且存在滚动视口；写邮件可打开并加载富文本工具栏，阅读区保留回复所有、附件与快速回复；1000px 宽度下语言按钮隐藏、主题分段与设置入口保留、侧栏切换为紧凑图标栏。控制台仅有预览预期的 `/wails/runtime` 404 与 Wails 浏览器提示，无运行时错误。
- 本步未执行打包（留待独立复审与打包步骤），未安装或启动安装包/桌面应用，未操作原工作区或 Alpha.1 参照树。

## 第四步：完整验证与回归测试

- 工作树与分支保持 `<integration-worktree>`、`integration/pr-132-v2`、HEAD `3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`；保留前序全部未提交与未跟踪成果，新增 4 个未跟踪测试文件。未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱、配置或外部邮件操作。

### 根目录 task verify

- 在补测试前后各执行一次根目录 `task verify`，两次均退出码 `0`：`setup`（`go mod download`、`pnpm --dir frontend install --frozen-lockfile`）、`bindings`（Wails 生成绑定）、`format:check`（`gofmt -l .` 无输出、Prettier）、`frontend:lint`、`frontend:build`（tsc + Vite 开发构建）、`frontend:test`（Node 193 项通过、Vitest 98 文件 209 项通过）、`go:vet`、`go:test`（全部包通过）、`go:build`。
- 工具链：Node `v22.19.0`、pnpm `12.6.0`、Go `1.26.2`。仅在 `desktop/.nvmrc` 不存在时原样复制根 `.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对副本哈希一致并删除，仅清理本次创建的副本。

### 补足本地模拟验证

- `services/agent_permission_test.go`（170 行）：覆盖后台自动化请求外部工具默认拒绝且不发审批事件；单次允许经 `ResolveToolPermission` 决策后放行并校验请求/结果/工具轨迹事件；非法决策拒绝；跨空间等待项不被列出、不被当前空间决策放行；本会话允许写入授权并按大小写不敏感工具名复用、其他工具仍需审批；会话上下文取消按超时拒绝并广播 `expired`。结合原有 `internal/agentharness/permission_gate_test.go`（DeferExecuteTool 自动放行、凭据硬拦截、越界 Read 询问、双向 stream-json 审批闭环）、`internal/mcpserver/tools_test.go` 发信审批流程与前端 `spec/agent-permission-approval.spec.tsx`、`McpSendApprovalDock.test.tsx`，形成权限审批本地闭环。
- `services/mail_workflows_test.go`（91 行）：覆盖 IMAP 智能归类写入开关按当前活动空间校验、仅列出 IMAP 邮箱并排除本地归档、无云端文件夹拒绝开启、新收邮件/已发邮件分方向切换、两方向关闭保留配置、预览不产生写入、本地归档与不存在邮箱拒绝开启。结合 `internal/syncer/smart_filing_test.go` 的开关控制入库移动与远端镜像入队、`services/contact_sync_worker_test.go` 的 IMAP 通讯录同步启停与跨空间拒绝，覆盖本机可模拟的 IMAP 写入开关路径。
- `services/mail_import_pst_test.go`（33 行）：覆盖 `StartMailImport` 在启动前拒绝空账户、空路径、不存在账户，以及本地归档账户开启“上传到 IMAP”开关返回 `ERR_INVALID_INPUT`。
- `internal/contacts/backup/delete_conflict_test.go`（139 行）：两台合成设备经加密批次交换，覆盖并发“删除联系人 vs 编辑名称/备注/分组”后收敛为删除、重放历史批次与重启后不复活、不产生新批次；覆盖并发“删除分组并移除成员 vs 新建联系人并加入该分组”后已删分组不残留、新联系人保留其余分组。均使用临时目录与合成 SQLite 库。
- PST 补传：使用 Go 模块缓存中 `go-pst` 自带 `data` 样例（`OMNIMAIL_PST_SAMPLES`，仅本地合成样例）执行 `go test -count=1 ./internal/mailimport ./internal/syncer -run PST -v` 全部通过：`TestPSTSampleToIMAP` 首次上传 19 个目录、17 封邮件、跳过 18 项、失败 0，重试上传 0 封且无重复目录，本地 EML 未误传；`TestPSTLocalThenRetry` 本地导入 19 目录/17 封并从本地补传；`TestPSTUploadAndRebind` 覆盖 APPEND 确认丢失后重试与普通收信重绑、重复上传防护。测试仅连接进程内模拟 IMAP 服务。

### 定向回归（`-count=1` 无缓存）

- Go 包：`./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer ./internal/agentharness ./internal/mcpserver ./internal/mailimport ./internal/groupname ./internal/contactval` 全部通过（后两者无测试文件，由调用方测试覆盖）。
- 上轮已复现问题：
  - 263 目录封停：`TestDirectorySyncDisabledKeepsCacheAndDoesNotReadCredentials`、`TestEnterpriseCachedDirectoryAndDraft` 通过；缓存读取与联想保留、入口零凭据读取。
  - 导出 505 人：`TestExportVCardExportsBeyondListLimitAndSelectedIDs` 通过。
  - 异常 vCard 与字段边界：`TestVCardImportFieldBoundaries`、`TestVCardPhoneEscapingAndTelURIRoundTrip`、`TestReadVCardFileIsBounded` 通过。
  - 81 字符历史分组与备份/同步：`TestLegacyLongGroupPreservedAcrossUpgradeSaveEditAndReopen`、`TestLegacyAbnormalDataBackupRestoreRoundTrip`、`TestLegacyAbnormalDataSyncAndFailureRetry`、`TestSyncCommitFailureRollsBackAndRetries` 通过。
  - 分组大小写：`TestGroupCaseDedupAndImportBoundaries`、`TestSaveContactValidatesEmailAndCanonicalGroups`、`TestMixedCaseGroupsUpgradeFilterRenameDeleteAndReopen` 通过。
  - 跨空间延迟串写与主题竞态：`services`/`profilemgr` 定向用例与 Vitest 全量（含 `settings-space-persist`、`theme-space-race`）通过。
  - 已完成日程仍提醒：`TestCalendarRemindersClaimOnce`、`TestRepeatedAllDayReminderUsesLocalMidnight`、`TestRepeatedCompletedReminderSkipsUntilRestored` 通过。
- 迁移：`TestV23ToV25MigrationAndReopen`、`TestV25SpaceUpgradesThroughV36AndV37`、`TestV36SpaceWithSyncStateUpgradesToV37AndReopens` 通过；使用合成旧库验证 v23、Alpha.1 结构 v25、带同步状态与目录缓存的 v36 升级、重开幂等、外键与完整性检查。
- 权限审批与发信审批：`TestDeferExecuteAutoAllowAndInteractivePermissionBridge`、`TestStreamableHTTPProtocolSensitiveGuardAndApprovalFlow`、`TestAgentPermissionApprovalFlow` 通过；前端对应 Vitest 在 `task verify` 中通过。
- 联系人跨设备删除冲突与同步：`TestSyncDeleteContactConflictConverges`、`TestSyncDeleteGroupConflictConverges`、`TestContactExchangeTwoDevices`、`TestContactExchangePages`、`TestContactSyncLifecycle`、`TestContactBackupScope` 通过。

### 静态与文档检查

- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全仓无冲突标记。
- 工作树 141 项：98 项已跟踪修改/删除、43 项未跟踪（含本任务记录与 4 个新测试文件）。所有修改/新增手写源码（含 Go、TS/TSX、CSS、测试）均 ≤200 行，最大为 `ChatBubbleCard.tsx` 200 行，新测试文件最大 170 行。
- 新增内容与未跟踪文件扫描未发现私钥、访问令牌或云服务密钥；测试使用合成密码与临时目录。
- 已检查变更文档相对链接无缺失、均为 UTF-8 无 BOM。未修改 `desktop/docs/` 下其他文档。

### 实际范围与未覆盖事项

- 本步未执行本地打包 `task package:windows:alpha`、安装或启动安装包/桌面应用，未做 Windows 托盘/WebView2/系统通知原生冒烟，未重新执行浏览器预览（沿用第三步 Vite 隔离预览证据），未连接真实 IMAP/OAuth/263 服务或真实邮箱，未操作主工作区与 Alpha.1 参照树。
- PST 仅使用 `go-pst` 模块缓存中的 `support.pst` 合成样例，未覆盖 `32-bit.pst`、`enron.pst` 或受保护/损坏 PST；真实邮箱写入权限与配额需在 Alpha.2 体验时另行确认。
- 联系人跨设备同步使用进程内加密批次与临时数据库模拟，未连接真实双机 IMAP 邮箱；权限审批与智能归类使用服务层与进程内模拟，未启动桌面 WebView 交互。
- 任务记录保持 `active/`，待后续独立复审、打包与体验完成后归档。

## 独立复审退回与后端增量修复（第二步·第 2 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留前序全部未提交/未跟踪成果，未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。复审第 5 项属桌面步骤，留待后续桌面步骤修复。

### 修复内容

1. **工具权限原子消费**：`services/agent_service_permissions.go` 的 `ResolveToolPermission` 在互斥锁内校验活动空间与等待项，首个有效决定原子删除等待项、投递决定且仅在 `allow_session` 时写入会话授权；重复或迟到决定找不到等待项，不再产生授权。`RequestToolPermission` 取消/超时通过 `expireWaiter` 与决定投递在锁下竞争，取消或过期先到则移除等待项且不产生授权；决定先到则按已接受决定返回。新增 `services/agent_permission_race_test.go` 覆盖同步订阅内 `deny` 后迟到 `allow_session`、`allow_once` 后迟到 `allow_session`、`allow_session` 后重复 `deny`、取消后迟到许可不产生授权及等待项清理，保留后台默认拒绝与跨空间检查。
2. **vCard 导出对话框安全**：`ExportVCard` 移至 `services/contact_vcard_export.go`；仅接受用户明确选择的非空路径，取消（含 Wails `ErrorCancelled` 文案）、空目标或未挂载窗口返回空路径且不写文件、不报成功，真实对话框错误原样返回；移除回退写入 `ProfileDir/exports/contacts-日期.vcf` 的逻辑；写文件改为同目录临时文件写入后替换，失败不截断已有文件并清理临时文件。新增 `services/contact_vcard_export_test.go` 覆盖无目标/空目标/取消/包装取消错误、真实错误、已有哨兵文件保护、显式选址成功（含指定 ID 过滤、临时文件清理）与写入失败不创建文件。
3. **新输入严格校验与历史 NUL 兼容**：`internal/contactval` 新增 `ValidNewText` 与字段长度常量（与 vCard 导入共用），`SaveContact` 拒绝 NUL/控制字符及超长字段，备注允许换行并归一 CRLF；历史 `ValidStoredText`/`ValidStoredAddress` 仅限制大小，保留 NUL 等旧异常内容；`backup/snapshot.go` 快照读取改为 Go 侧小写邮箱/别名（避免 SQLite `lower` 处理 NUL 文本问题），备份/恢复/增量同步可完整往返含 NUL 备注的旧联系人与正常联系人。实际发信边界仍由 `mailproto.IsValidEmailAddress`/`ValidateOutgoingRecipients` 严格拒绝异常地址。新增 `internal/contacts/validation_test.go`、`internal/contacts/backup/legacy_nul_test.go`、`internal/storage/contact_nul_migration_test.go` 与发信边界断言。
4. **跨设备分组改名与并发移除成员**：`internal/contacts/backup/sync_groups.go` 新增按 Unicode 大小写折叠身份计算成员增删的 `reconcileGroups`，`editPerson` 分组使用该函数并映射云端规范名，别名邮箱仍保持独立精确集合逻辑；新增 `internal/contacts/backup/group_rename_conflict_test.go` 用 `seedConflictDevices` 覆盖 A 改名 `Team→TEAM` 与 B 并发移除 `keep` 的双批次顺序、重放历史与重开，两端均收敛为 `keep` 不在 `TEAM` 且其他成员保留。
5. **真实旧库结构迁移测试**：新增 `internal/storage/legacy_db_fixture_test.go`，从 v1 基础结构按真实迁移顺序构建 v23/v25/v36 旧库并断言起点 `MAX(version)` 与旧结构缺失/存在；`calendar_contact_migration_test.go` 改为 v23 真实旧库升级到 v37 并重开；`contact_groups_v37_test.go` 改为 v25 真实旧库升级 v36/v37、v36 带同步状态与企业目录缓存真实旧库升级 v37 并重开；核对版本、触发器、外键、完整性与级联删除。

### 验证结果（第 2 轮）

- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全部修改/新增手写源码均 ≤200 行。
- 定向回归：`go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer ./internal/mailproto` 全部通过（含 `TestPermissionFirstDecisionWinsAndDenyDoesNotLeakGrant`、`TestPermissionCancelRejectsLateSessionGrant`、`TestExportVCardCancelAndNoTargetPreserveExistingFile`、`TestExportVCardExplicitTargetWritesSelectedContacts`、`TestExportDoesNotRelaxOutgoingRecipientValidation`、`TestNewInputRejectsControlCharacters`、`TestLegacyNulNoteBackupRestore`、`TestLegacyNulNoteSyncAndReopen`、`TestV36LegacyNulNoteUpgradesAndBacksUp`、`TestSyncGroupRenameAndConcurrentMemberRemovalConverges` 及真实旧库迁移用例）。
- 根目录 `task verify` 退出码 `0`：`setup`、`bindings`、`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`（Node 193 项、Vitest 98 文件 209 项通过）、`go:vet`、`go:test` 全部包、`go:build` 均通过。工具链 Node `v22.19.0`、pnpm `12.6.0`：仅在 `desktop/.nvmrc` 不存在时临时原样复制根 `.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对副本哈希一致并已删除，仅清理本次创建副本。
- 复审第 5 项（`frontend/src/state/useWorkspaceTheme.ts` 延迟设置响应绑定空间及 `AiConsentModal`/`PrivacyTab` 异步响应）未在本后端步骤修改，留待后续桌面步骤修复并补 jsdom 延迟响应回归。

## 独立复审退回与后端增量修复（第二步·第 3 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留前序全部未提交/未跟踪成果，未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。第 2 轮复审其余项已通过，本轮仅修复两项后端阻塞问题。

### 修复内容

1. **取消/过期窗口内的智能体授权**：`services/agent_service_permissions.go` 的等待项在发布前绑定请求上下文 `ctx` 与截止时间 `expiresAt`；`ResolveToolPermission` 在消费锁内检查 `ctx.Err()` 与有效期，已取消或过期时只标记过期、返回拒绝且不写会话授权；`RequestToolPermission` 在已取消上下文入口直接拒绝（不复用已有会话授权），取消/超时与决定投递通过锁下 `finishWaiter` 竞争：取消/超时先到清理等待项并广播 `expired`，决定先于取消/过期生效时保留合法决定；`agentPermWaitTimeout` 调整为包级变量便于测试过期窗口。新增 `services/agent_permission_expiry_test.go` 覆盖同步订阅内取消后立即 `allow_session`、过期后迟到许可、下一轮重新审批且被拒、先决策后取消仍有效、已取消上下文不复用已有授权及 `expired` 广播。
2. **NUL 地址完整身份与别名表**：新增 SQLite v38 `internal/storage/contact_aliases_v38.go`（`contactAliasesIdentityVersion = 38`，接入 `migration_tail.go`），在 Go 侧按完整小写地址规范化/去重旧别名，将 `contact_aliases` 重建为无 `COLLATE NOCASE` 的完整地址主键，保留 `idx_contact_aliases_owner` 并恢复 v36 别名同步触发器，变更时标记待同步。新增 `internal/contacts/backup/address_index.go`，备份恢复与增量同步改为 Go 侧完整地址身份索引：`merge.go` 的联系人/别名归属查找、`sync_write.go` 的联系人更新/删除与别名清理/写入均按精确主键 `id` 或完整地址键操作，不再使用 `COLLATE NOCASE`/`lower` 截断比较；普通邮箱保持大小写不敏感兼容，发信仍由 `mailproto` 严格校验；`contacts/merge.go` 写入备用邮箱时规范化为完整小写地址。新增 `internal/storage/contact_nul_addresses_test.go`（v36 旧别名表升级 v38、NUL 别名共存、触发器、v36 含 `x\x00a`/`x\x00b`/正常地址旧库升级、导出、全本恢复 3 人）与 `internal/contacts/backup/legacy_nul_address_test.go`（NUL 地址+别名备份恢复归属、跨设备初始对齐、单人编辑、单人删除、重放与重开，验证第二 NUL 地址与正常联系人不被误删）。

### 验证结果（第 3 轮）

- `gofmt -l internal services` 无输出；`git diff --check HEAD` 通过；全部修改/新增手写源码均 ≤200 行（`agent_service_permissions.go` 200 行，新测试最大 189 行）。
- 定向回归：`go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer ./internal/mailproto ./internal/chatview ./internal/ai` 全部通过；新增/相关用例 `TestPermissionCancelInsideRequestHandlerRejectsImmediateDecision`、`TestPermissionExpiryRejectsLateDecisionAndReapproves`、`TestPermissionResolvedBeforeCancelStaysValidAndCanceledContextDoesNotReuseGrant`、`TestPermissionFirstDecisionWinsAndDenyDoesNotLeakGrant`、`TestPermissionCancelRejectsLateSessionGrant`、`TestV38LegacyNulAliasesUpgradeSchemaAndTriggers`、`TestV36NulAddressesUpgradeBackupRestore`、`TestLegacyNulAddressesBackupRestoreAndAliases`、`TestLegacyNulAddressesSyncEditDeleteReplayReopen`、迁移与分组并发用例均通过。
- 根目录 `task verify` 退出码 `0`（setup、bindings、format:check、frontend:lint、frontend:build、frontend:test、go:vet、go:test 全部包、go:build 通过）。仅临时复制根 `.nvmrc` 到 `desktop/.nvmrc`（Node `v22.19.0`、pnpm `12.6.0`，SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对哈希一致并已删除。
- 更新 `docs/development/ENTERPRISE_DIRECTORY.md` 与 `docs/architecture/OVERVIEW.md`，补充 v38 别名表与完整地址身份同步说明。

## 第三步复审返工（第 2 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留前序未提交/未跟踪成果，未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。本轮只处理独立复审第 5 项前端异步设置响应空间绑定，第 1–4 项后端修复沿用第二步第 2 轮成果。

### 修复内容

- `frontend/src/state/useWorkspaceTheme.ts`：`applySettingsFromBackend(patch, forProfileId?)` 与 `updateSettings(patch, forProfileId?)` 在入口核对显式/隐式发起空间与当前活动空间（`profileIdRef`），不匹配直接返回；语言副作用 `setCurrentLanguage` 仅在空间匹配时执行，React updater 内再次核对空间后才合并设置；`toggleTheme` 复用同一守卫。
- 异步设置响应全部在发起时捕获空间 ID，并在响应应用时携带该 ID：`AiConsentModal`、`PrivacyTab`、`SyncTab`、`TranslationSettingsTab`、`AiSettingsTab`、`OAuthClientIdCard`、`useReplySettings`、`OtpExtractCard`（保存与清除）、`useMcpStore`（服务配置与暂停）、`useAgentConfigActions`（设置保存与知识库选择）、`useAiProviderForm`/`AiProviderCard`。`useMcpStore` 同时在响应后核对当前空间再更新本地状态。
- 新增 jsdom 回归：`spec/settings-space-response.spec.tsx` 使用真实 `useWorkspaceThemeSettings` hook 验证保存 A 回调后切到 B，再调用 A 的 `{ aiRequireConfirmEachTime: false, language: "en-US" }` 或延迟返回响应，B 的设置、主题、语言与 `document.lang` 均不变，且显式携带错误空间 ID 会被拒绝；`spec/settings-component-space-response.spec.tsx` 验证 `PrivacyTab` 延迟响应在切换空间后只携带发起空间 ID、不修改新空间设置。扩展 `spec/themeRaceHarness.tsx` 暴露当前 hook API 供旧回调测试。
- 同步更新 `docs/architecture/OVERVIEW.md` 与 `docs/plans/CURRENT.md` 中关于异步设置响应绑定空间的说明。

### 验证结果（第 2 轮）

- `pnpm --dir desktop/frontend format:check`、`lint`、`typecheck` 通过；新增及关联定向 Vitest（`settings-space-response`、`settings-component-space-response`、`settings-space-persist`、`theme-space-race`）4 文件 9 项通过。
- 根目录 `task verify` 退出码 `0`：`setup`、`bindings`、`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`（Node 193 项、Vitest 100 文件 213 项通过）、`go:vet`、`go:test` 全部包、`go:build` 均通过。工具链 Node `v22.19.0`、pnpm `12.6.0`：临时复制根 `.nvmrc` 到 `desktop/.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对哈希一致并已删除，仅清理本次创建副本。
- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全部修改/新增手写源码 ≤200 行。本轮无界面样式变化，未重跑浏览器预览与打包，留待独立复审与打包步骤。

## 第四步复审返工验证（第 2 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留第二步、第三步第 2 轮及前序全部未提交/未跟踪成果。工作树 157 项：98 项已跟踪修改、6 项删除、53 项未跟踪。未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。

### 根目录 task verify（第 2 轮）

- 执行根目录 `task verify` 退出码 `0`：`setup`（`go mod download`、`pnpm --dir frontend install --frozen-lockfile`）、`bindings`、`format:check`（`gofmt -l .` 无输出、Prettier）、`frontend:lint`、`frontend:build`（tsc + Vite 开发构建）、`frontend:test`（Node 193 项通过、Vitest 100 文件 213 项通过，含新增 `settings-space-response.spec.tsx` 与 `settings-component-space-response.spec.tsx`）、`go:vet`、`go:test`（全部包通过）、`go:build`。
- 工具链：Node `v22.19.0`、pnpm `12.6.0`。仅在 `desktop/.nvmrc` 不存在时原样复制根 `.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对哈希一致并删除，仅清理本次创建副本。

### 定向回归（第 2 轮，`-count=1` 无缓存）

- `go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer ./internal/mailproto ./internal/agentharness ./internal/mcpserver ./internal/mailimport` 全部通过。
- 复审第 1 项权限原子消费：`TestPermissionFirstDecisionWinsAndDenyDoesNotLeakGrant`、`TestPermissionCancelRejectsLateSessionGrant`、`TestAgentPermissionApprovalFlow` 通过；覆盖同步订阅内拒绝后迟到本会话许可不授权、单次许可后迟到许可不升级、重复拒绝、取消后迟到许可不授权、等待项清理、后台默认拒绝与跨空间隔离。
- 复审第 2 项导出对话框安全：`TestExportVCardCancelAndNoTargetPreserveExistingFile`、`TestExportVCardExplicitTargetWritesSelectedContacts`、`TestExportDoesNotRelaxOutgoingRecipientValidation`、`TestExportVCardExportsBeyondListLimitAndSelectedIDs` 通过；取消/空目标不写文件不报成功、已有哨兵文件不被截断、显式选址成功并清理临时文件、真实错误返回、发信地址校验不放松。
- 复审第 3 项历史 NUL 兼容与新输入严格校验：`TestNewInputRejectsControlCharacters`、`TestLegacyNulNoteBackupRestore`、`TestLegacyNulNoteSyncAndReopen`、`TestV36LegacyNulNoteUpgradesAndBacksUp`、`TestLegacyAbnormalDataBackupRestoreRoundTrip`、`TestLegacyAbnormalDataSyncAndFailureRetry`、`TestVCardImportFieldBoundaries`、`TestVCardPhoneEscapingAndTelURIRoundTrip` 通过。
- 复审第 4 项分组改名与并发移除成员：`TestSyncGroupRenameAndConcurrentMemberRemovalConverges`（`rename-first` 与 `remove-first` 两种 UID 顺序，含重放与重开）通过；`TestSyncDeleteContactConflictConverges`、`TestSyncDeleteGroupConflictConverges` 继续通过。
- 复审第 5 项前端异步响应空间绑定：完整 Vitest 100 文件 213 项通过（含 `settings-space-response`、`settings-component-space-response`、`settings-space-persist`、`theme-space-race`）；jsdom 使用真实 `useWorkspaceThemeSettings` hook 验证 A 的延迟响应不修改 B 的设置、主题、语言与 `document.lang`，`PrivacyTab` 延迟响应只携带发起空间 ID。
- 迁移真实旧库：`TestV23ToLatestMigrationAndReopen`、`TestV25SpaceUpgradesThroughV36AndV37`、`TestV36SpaceWithSyncStateUpgradesToV37AndReopens`、`TestV36LegacyNulNoteUpgradesAndBacksUp` 通过；旧库由 `legacy_db_fixture_test.go` 按真实迁移顺序构建并断言起点版本与旧结构。
- 其他关键回归：`TestDirectorySyncDisabledKeepsCacheAndDoesNotReadCredentials`、`TestSmartFilingSwitchesScopedToCurrentProfileAndImap`、`TestStartMailImportPstUploadSwitchRequiresImapTarget`、`TestGroupCaseDedupAndImportBoundaries`、`TestLegacyLongGroupPreservedAcrossUpgradeSaveEditAndReopen`、`TestMixedCaseGroupsUpgradeFilterRenameDeleteAndReopen`、`TestCalendarRemindersClaimOnce`、`TestRepeatedAllDayReminderUsesLocalMidnight`、`TestRepeatedCompletedReminderSkipsUntilRestored` 通过。
- PST 本机模拟（`OMNIMAIL_PST_SAMPLES` 指向 `go-pst` 模块缓存 `data`，仅合成样例）：`TestPSTSampleToIMAP` 首次 19 目录、17 封上传、18 跳过、0 失败，重试上传 0 封；`TestPSTLocalThenRetry` 19 目录/17 封本地导入并补传；`TestPSTUploadAndRebind` 通过。

### 静态与文档检查（第 2 轮）

- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全仓无冲突标记。
- 全部修改/新增手写源码（含 Go、TS/TSX、CSS、测试）均 ≤200 行；新增第 2 轮文件最大为 `agent_permission_race_test.go` 130 行，`contact_vcard_export.go` 103 行，`legacy_db_fixture_test.go` 124 行。
- 新增内容与未跟踪文件扫描未发现私钥、访问令牌或云服务密钥；测试使用合成密码与临时目录。
- 变更文档相对链接无缺失、均为 UTF-8 无 BOM。

### 实际范围与未覆盖事项（第 2 轮）

- 本步未执行 `task package:windows:alpha`、未安装或启动桌面程序、未做原生窗口冒烟、未重跑浏览器预览（本轮无界面样式变化，前端空间绑定由 jsdom 用例与完整 Vitest 覆盖）、未连接真实 IMAP/OAuth/263 或真实邮箱、未操作主工作区与 Alpha.1 参照树。
- PST 仅使用 `support.pst` 合成样例；真实双机 IMAP 同步、真实邮箱写入权限与配额仍待 Alpha.2 体验确认。
- 任务记录保持 `active/`，待独立复审通过后再进入打包与体验。

## 第六步：Windows Alpha.2 打包与核验

- 使用同一独立工作树 `<integration-worktree>`、分支 `integration/pr-132-v2`、HEAD `3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265` 执行 `task package:windows:alpha VERSION=v0.1.0-alpha.2`。未切分支、未重建、未重置、未提交、未推送、未打标签、未发布、未安装或启动桌面程序，未操作主工作区、Alpha.1 参照树或外部邮箱。
- Node `v22.19.0`、pnpm `12.6.0`、NSIS `3.x` 可用。系统 pnpm shim 受本机 NVM 防火墙拦截，本次仅在打包进程 PATH 前置已安装的 pnpm 可执行目录，未改全局配置、未安装依赖、未创建 `desktop/.nvmrc`。
- 打包重新完成 Wails 绑定、前端生产构建、Windows `GOOS=windows`、`GOARCH=amd64`、`CGO_ENABLED=0` 主程序编译、NSIS 安装包生成和 SHA-256 清单生成。Vite 仅提示既有大 chunk 建议，未形成失败。
- 本机没有可用的 `signtool.exe`，默认自签名证书创建因系统证书提供程序返回 `0x80070002` 失败。随后仅在临时目录用 .NET `CertificateRequest` 生成代码签名用途的自签名 PFX，通过已有 `WINDOWS_SIGN_PFX_BASE64`、`WINDOWS_SIGN_PFX_PASSWORD` 入口完成主程序和安装包签名。为兼容当前 Windows 密钥存储限制，仅在本次打包进程临时使用 `EphemeralKeySet`，签名脚本原始字节已恢复，恢复后 Git blob 与 HEAD 一致。PFX、密码、临时脚本和临时目录均已清理。
- 交付包为 `dist/release/v0.1.0-alpha.2/OmniMail-windows-Setup-v0.1.0.alpha.2.exe`，绝对路径为 `<integration-worktree>\dist\release\v0.1.0-alpha.2\OmniMail-windows-Setup-v0.1.0.alpha.2.exe`，字节数 `12,547,520`。PE 头实测为 NSIS x86 启动器（Machine `0x014C`、PE32），安装脚本启用 64 位 Program Files，内置主程序在打包阶段实测按 Windows x64 编译（Machine `0x8664`、PE32+），版本脚本和安装包资源均为 `v0.1.0-alpha.2`、文件版本 `0.1.0.2`。
- 安装包 `Get-AuthenticodeSignature` 检出签名主体 `CN=OmniMail`、指纹 `66318F1D92AEF6DC78CDDC81D97CDA8C2801CE23`。签名状态为 `UnknownError`，仅因一次性自签名根证书未加入当前用户信任根，签名本身存在并通过脚本的签名主体校验。当前环境没有企业或发布证书，用户体验时可能看到 Windows SmartScreen 或未受信任发布者提示。
- `SHA256SUMS.txt` 的清单值为 `0b69197fdee196dfd339d6b601b686e12b5415ed57159e76af607abe02e5ccab`，对安装包重新计算得到相同值。目标目录仅保留安装包和清单。`.info.generated.json`、`.syso`、`.stage-v0.1.0-alpha.2`、`desktop/.nvmrc` 均不存在，临时签名目录和脚本均无残留。
- 打包后 `git status --short` 仍为前序 163 条未提交变动，未出现绑定生成、签名脚本或其他源码的新增差异。未执行安装包安装、原生窗口冒烟、真实邮箱连接或真实数据操作。Alpha.2 仅供本地体验，数据备份和回退请使用临时合成数据，体验前保留现有工作树、分支和包目录，出现问题时删除本地体验数据并回到 `integration/pr-132-v2` 的未提交工作树，不向 `dev` 推送或创建 PR。

## 第三步复核（第 3 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留前序全部未提交/未跟踪成果。未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。
- 独立复审明确未发现需额外改动的前端阻塞；两项后端阻塞问题（取消/过期窗口内智能体授权、NUL 地址完整身份与别名表）已由第二步第 3 轮修复并记录在树中，本轮未改动前端或后端源码。
- 复核确认绑定仍为 `ProfileService.UpdateAppSettings(profileID, patch)`，`desktop/frontend/bindings` 与源码一致；前端异步设置响应空间绑定、顶栏/空间头像/灯箱/虚拟列表与 263 目录停用提示保持第 1–2 轮实现。
- 根目录 `task verify` 退出码 `0`：`setup`、`bindings`、`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`（Node 193 项、Vitest 100 文件 213 项通过，含 `settings-space-response` 与 `settings-component-space-response`）、`go:vet`、`go:test` 全部包、`go:build` 通过。仅临时复制根 `.nvmrc` 到 `desktop/.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对哈希一致并已删除。
- `git diff --check HEAD` 通过；全部修改/新增手写源码 ≤200 行。本轮无界面变化，未重跑浏览器预览与打包，留待独立复审与打包步骤。

## 第四步复审返工验证（第 3 轮）

- 工作树、分支与 HEAD 不变（`<integration-worktree>`、`integration/pr-132-v2`、`3cd4a8f7c7381377b4c9e6e14ae86668c4e6c265`）；保留第二步第 3 轮及前序全部未提交/未跟踪成果。工作树 163 项：99 项已跟踪修改、6 项删除、58 项未跟踪。未提交、未推送、未打标签、未启动桌面程序、未使用真实邮箱或配置。

### 根目录 task verify（第 3 轮）

- 执行根目录 `task verify` 退出码 `0`：`setup`（`go mod download`、`pnpm --dir frontend install --frozen-lockfile`）、`bindings`、`format:check`（`gofmt -l .` 无输出、Prettier）、`frontend:lint`、`frontend:build`（tsc + Vite 开发构建）、`frontend:test`（Node 193 项通过、Vitest 100 文件 213 项通过）、`go:vet`、`go:test`（全部包通过）、`go:build`。
- 工具链：Node `v22.19.0`、pnpm `12.6.0`。仅在 `desktop/.nvmrc` 不存在时原样复制根 `.nvmrc`（SHA-256 `3151949A8B43E7DF5385B69FBAEB5652BBDC7F7924E4278D550348F42B103F13`），验证后核对哈希一致并删除，仅清理本次创建副本。

### 定向回归（第 3 轮，`-count=1` 无缓存）

- `go test -count=1 ./internal/contacts/... ./internal/storage ./internal/profilemgr ./services ./internal/syncer ./internal/mailproto ./internal/agentharness ./internal/mcpserver ./internal/mailimport ./internal/chatview ./internal/ai` 全部通过。
- 复审第 1 项取消/过期窗口内授权：`TestPermissionCancelInsideRequestHandlerRejectsImmediateDecision`（同步订阅内取消后立即 `allow_session` 被拒，下一轮重新审批且不产生持续授权）、`TestPermissionExpiryRejectsLateDecisionAndReapproves`（过期后迟到许可被拒并重新审批）、`TestPermissionResolvedBeforeCancelStaysValidAndCanceledContextDoesNotReuseGrant`（先决策后取消仍有效、已取消上下文不复用授权、`expired` 广播）通过；保留 `TestPermissionFirstDecisionWinsAndDenyDoesNotLeakGrant`、`TestPermissionCancelRejectsLateSessionGrant`、`TestAgentPermissionApprovalFlow` 全部通过。
- 复审第 2 项 NUL 地址完整身份与别名表：`TestV38LegacyNulAliasesUpgradeSchemaAndTriggers`（v36 旧别名表升级 v38、NUL 别名共存、触发器与同步标记）、`TestV36NulAddressesUpgradeBackupRestore`（v36 含 `x\x00a`/`x\x00b`/正常地址旧库升级 v37/v38、导出与全本恢复 3 人）、`TestLegacyNulAddressesBackupRestoreAndAliases`（NUL 地址+别名备份恢复归属、跨设备对齐）、`TestLegacyNulAddressesSyncEditDeleteReplayReopen`（单人编辑、单人删除、重放与重开，验证第二 NUL 地址与正常联系人不被误删）通过。
- 其余复审项与既有回归继续通过：`TestNewInputRejectsControlCharacters`、`TestLegacyNulNoteBackupRestore`、`TestLegacyNulNoteSyncAndReopen`、`TestV36LegacyNulNoteUpgradesAndBacksUp`、`TestExportVCardCancelAndNoTargetPreserveExistingFile`、`TestExportVCardExplicitTargetWritesSelectedContacts`、`TestExportDoesNotRelaxOutgoingRecipientValidation`、`TestSyncGroupRenameAndConcurrentMemberRemovalConverges`（`rename-first`/`remove-first`）、`TestSyncDeleteContactConflictConverges`、`TestSyncDeleteGroupConflictConverges`、`TestLegacyAbnormalDataBackupRestoreRoundTrip`、`TestLegacyAbnormalDataSyncAndFailureRetry`、`TestV23ToLatestMigrationAndReopen`、`TestV25SpaceUpgradesThroughV36AndV37`、`TestV36SpaceWithSyncStateUpgradesToV37AndReopens`、`TestCalendarRemindersClaimOnce`、`TestRepeatedAllDayReminderUsesLocalMidnight`、`TestRepeatedCompletedReminderSkipsUntilRestored` 通过。
- PST 本机模拟（`go-pst` 模块缓存 `support.pst` 合成样例 + 进程内 IMAP）：`TestPSTSampleToIMAP` 首次 19 目录、17 封上传、18 跳过、0 失败，重试上传 0 封；`TestPSTLocalThenRetry` 19 目录/17 封本地导入并补传；`TestPSTUploadAndRebind` 通过。
- 前端：完整 Vitest 100 文件 213 项通过（含 `settings-space-response`、`settings-component-space-response`、`settings-space-persist`、`theme-space-race` 等）；本轮未改动前端源码。

### 静态与文档检查（第 3 轮）

- `gofmt -l .` 无输出；`git diff --check HEAD` 通过；全仓无冲突标记。
- 全部修改/新增手写源码（含 Go、TS/TSX、CSS、测试）均 ≤200 行；第 3 轮新增/修改文件最大为 `agent_service_permissions.go` 200 行、`legacy_nul_address_test.go` 189 行、`agent_permission_expiry_test.go` 159 行。
- 新增内容与未跟踪文件扫描未发现私钥、访问令牌或云服务密钥；测试使用合成密码与临时目录。
- 变更文档相对链接无缺失、均为 UTF-8 无 BOM。

### 实际范围与未覆盖事项（第 3 轮）

- 本步未执行 `task package:windows:alpha`、未安装或启动桌面程序、未做原生窗口冒烟、未重跑浏览器预览（本轮无界面变化）、未连接真实 IMAP/OAuth/263 或真实邮箱、未操作主工作区与 Alpha.1 参照树。
- PST 仅使用 `support.pst` 合成样例；真实双机 IMAP 同步、真实邮箱写入权限与配额仍待 Alpha.2 体验确认。
- 任务记录保持 `active/`，待独立复审通过后再进入打包与体验。
