# TASK-20261127-011：修复「关于 OmniMail」Alpha 三轨通道展示、重复标题挤压换行与构建时间格式化

- **状态**：`Completed`
- **日期**：`2026-11-27`
- **实现提交**：`96f258f`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.3`（`dist/release/v0.0.2-alpha.3/OmniMail-windows-Setup-v0.0.2.alpha.3.exe`，`7.44 MB`，PE `0.0.2.3`，SHA-256：`940cf806fc3b13d1df9fb4a8b03d622120aa0f32381b7839456851028d7901a6`，未发布线上 Release）
- **设计稿基准**：`E:\go\高保真设计图\OmniMail\OmniMail-redesign.fig`（`page_id: 273908584:15`，亮色 `1758203748:1459` / 暗色 `1758203748:1658`）

## 1. 背景与根因

1. `desktop/version.go` 中 `GetAppBuildInfo()` 将 `ch == "alpha"` 合并写入了 `IsBeta: ch == "beta" || ch == "alpha"`，且前端 `AboutVersionCard.tsx` 仅按布尔值 `buildInfo.isBeta` 二元展示，导致 `v0.0.2-alpha.1` 被误显为「Beta 测试版」。
2. `AboutVersionCard.tsx` 调用 `<BrandLogo size={42} />` 时未传 `showWordmark={false}`，在 `OmniMail Desktop` 左侧重复渲染了 `OmniMail` 字标，挤压顶行导致右侧「立即检查更新」按钮换行。
3. 构建时间直接通过邮件相对时间格式化器透出了裸 ISO UTC 字符串（如 `2026-11-27T12:09:02Z`），未转换为本地时区可读的 `YYYY-MM-DD HH:mm`。

## 2. 实际改动摘要

- **后端（Go）**：
  - `desktop/version.go`：扩展 `AppBuildInfo` 增加 `IsAlpha`、`IsPrerelease` 字段，并将 `IsBeta` 收紧为严格 `ch == "beta"`；同步通过 `task bindings` 更新 `desktop/frontend/bindings/omnimail/models.ts`。
  - `desktop/window_boot.go` & `desktop/updater_service.go`：新增 `sanitizeStoredUpdateChannel` 保留磁盘上未手动选择时的空 `UpdateChannel`；`GetUpdatePreferences()` 与 `CheckForUpdates()` 在用户首次运行未显式选择偏好且当前构建为预发布版（`alpha` / `beta`）时默认订阅 `"beta"` 流，一旦用户显式保存 `"stable"` 或 `"beta"` 则严格尊重用户保存值。
  - `desktop/desktop_service_test.go` & `desktop/updater_service_test.go`：扩充 `TestDualTrackVersionComparisonAndBuildInfo`（覆盖 `v0.0.2-alpha.1` 自动推断与显式 `alpha` 注入、跨轨版本比较）并新增 `TestPrereleaseDefaultUpdateChannelAndExplicitOverride`。
- **前端（React / TypeScript / CSS / i18n / 测试）**：
  - `desktop/frontend/src/utils/updateFormat.ts`：新增 `BuildChannel`、`resolveBuildChannel(channel, version)` 与 `formatBuildTimestamp(raw)`（本地 24 小时制 `YYYY-MM-DD HH:mm`，空或 `"dev"` 返回 `""`）。
  - `desktop/frontend/src/components/settings/AboutVersionCard.tsx`：改为 `<BrandLogo size={42} showWordmark={false} />`；顶行采用 `alignItems: "center"` + 左侧 `flex: "1 1 auto", minWidth: 0` + 右侧按钮 `flexShrink: 0`；接入三轨徽章（`pill-alpha` / `pill-warning` / `pill-accent`）与 `formatBuildTimestamp`。
  - `desktop/frontend/src/components/settings/SettingsSidebarNav.tsx`、`UpdateFlowModal.tsx`、`updaterApi.ts`：侧边栏底部卡片在无更新提醒且为 `alpha`/`beta` 时展示紧凑短标（有新版本时继续优先显示更新胶囊）；更新弹窗副标题支持 ` (Alpha)` / ` (Beta)` 三轨后缀；补齐 `DEFAULT_BUILD_INFO` 新字段。
  - `desktop/frontend/src/styles/controls.css` & `about-updater.css`：复用 `tokens.css` 既有变量新增 `.pill-alpha` 与侧栏短标色阶，并补充 `@media (prefers-reduced-motion: reduce)` 下 `.about-channel-seg-btn { transition: none; }`。
  - `desktop/frontend/src/i18n/zh|en/settingsAdvanced.ts` & `updater.ts`：补充中英文 `aboutAlphaBadge`（`Alpha 预览版` / `Alpha`），优化 `aboutChannelTitle` / `aboutChannelDesc` 说明其与上方当前安装包通道独立。
  - `desktop/frontend/tests/updater-ui.test.mjs`：新增三轨通道解析、ISO 构建时间本地化及源码门禁断言。

## 3. 验证结果

- `task verify`：通过（Wails bindings、`gofmt`、Prettier、ESLint、前端构建、前端 142 项 Node 单测 + 4 项 Vitest 组件测试、`go vet ./...`、`go test ./...`、Go 开发构建全绿）。
- `cd desktop && go vet ./... && go test . ./internal/updater/...`：通过。
- `cd desktop/frontend && npm run typecheck && npm test && npm run build`：通过。
- 行数门禁核验：所有修改的前后端手写源码与测试文件均 `<= 200` 行（最高为 `AboutVersionCard.tsx` 197 行）。
- 本地更新包构建：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.3` 生成 `CN=OmniMail` 数字签名的安装包及 `SHA256SUMS.txt`，供本地覆盖升级实测。
- 未验证事项：未由代理直接启动桌面 GUI 进程做人工肉眼走查，交由用户在本地安装 `v0.0.2-alpha.3` 实测。
- 关联文档：[产品范围](../../../../../product/PRD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。
