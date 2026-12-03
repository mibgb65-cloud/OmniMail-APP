# TASK-20261201-004: macOS Dock 与 Windows 任务栏/托盘未读角标及系统主题自适应图标

- **状态**：Completed
- **实现提交**：`cf8068012fb97e5854fc48f689d4306dcc19b241`
- **关联 Issue**：[#38](https://github.com/mibgb65-cloud/OmniMail-APP/issues/38)
- **分支 / 工作树**：`feat/native-unread-badge-and-theme-icon`（独立工作树 `.task/issue-38-dock-taskbar-badge`，基于 `origin/dev` `07f1450`，与主工作区 `#17` 完全隔离）
- **关联文档**：[`docs/development/BUILD.md`](../../../../../development/BUILD.md)、[`docs/development/TESTING.md`](../../../../../development/TESTING.md)、[`docs/plans/CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 原始需求与验收口径

围绕 GitHub Issue #38，一次性实现 **macOS 与 Windows 双端**原生未读邮件角标与系统浅色/深色外观自适应图标：

1. **统一未读数真源与全链路实时联动**：对齐左侧导航栏统一「收件箱」未读数（当前已解锁活跃空间 `search.GetFolderCounts(sess.DB, "").Counts["inbox"]`），覆盖冷启动会话打开、后台 IMAP/JMAP 同步、单封标已读/未读、全部标已读与撤销、归档/删除、规则执行、移除账户、空间切换及 PIN 锁屏/解锁；`0` 未读或进入 PIN 锁定态时立即清除所有角标与红点。
2. **双端角标呈现规范**：macOS Dock 对齐原生「邮件（Mail.app）」展示精确未读数（无 `999+` 截断）；Windows 任务栏绑定 `mainWin` 原生 `HWND` 调用 `ITaskbarList3::SetOverlayIcon`（`1~99` 显示精确数字，`>99` 显示 `99+`，窗口恢复显示时自动重放），并在系统托盘图标右上角叠加高对比未读红点与悬停计数。
3. **系统浅/深色外观自适应图标**：新增 `desktop/build/darwin/appicon-dark.png`（`1024×1024` RGBA 留白网格）与 `desktop/build/appicon-dark.png`（`512×512` RGBA），启动及监听系统外观变更事件时动态同步 macOS Dock/状态栏图标与 Windows 系统托盘/窗口 `WM_SETICON` 图标。

## 2. 实际改动摘要

1. **双端深色品牌图标资产**：
   - 基于 `desktop/frontend/src/assets/brand/logo-dark.svg` 4x 超采样生成 `desktop/build/appicon-dark.png`（`512×512` RGBA）与 `desktop/build/darwin/appicon-dark.png`（`1024×1024` RGBA，居中 `824×824` 内容留白对齐 Apple 图标网格）。
   - 更新 `desktop/app_icon_darwin.go`、`desktop/app_icon_other.go` 与 `desktop/tray_and_instance.go`，在保留 `appIconForPlatform()` 兼容签名的基础上新增 `appIconForTheme(dark bool)`。
2. **跨平台纯 Go 角标渲染与统一协调器（全部文件 `<= 200` 行，零 CGO 外部字体依赖）**：
   - `desktop/native_badge_state.go`、`native_badge_glyphs.go`、`native_badge_render.go`、`native_badge_image_ops.go`：提供 macOS 精确数字 / Windows `99+` 格式化、线程安全状态去重、PIN 锁屏未读清零守卫，以及基于非预乘 `image.NRGBA` 2x 超采样的 `48×48` 任务栏覆盖角标 PNG 与 `64×64` 托盘右上角未读红点图标渲染缓存。
   - `desktop/native_shell_runtime.go`、`desktop/main.go`：实现 `profilemgr.SessionHook`（`OnSessionOpened` 同步未读、`OnSessionClosing` 即时清零）并统一订阅 `events.MailDelta`、`events.ProfileSwitched`、`events.AccountStatus` 与 `syncMgr.SetUnreadCallback`。
   - `desktop/platform_darwin.go`、`desktop/platform_windows.go`、`desktop/platform_other.go`：macOS 通过内部 `dock.New()`（不暴露前端 RPC）与 `ApplicationDidChangeTheme` / `ApplicationDidChangeEffectiveAppearance` 同步 Dock 图标、角标与单槽状态栏图标；Windows 在主线程通过 `ITaskbarList3::SetOverlayIcon`、`WM_SETICON` 与 `SetDarkModeIcon` 同步任务栏角标、窗口图标与托盘图标，并在托盘唤醒恢复窗口时自动重放角标。
3. **测试与文档更新**：
   - 新增 `desktop/native_badge_state_test.go` 与 `desktop/frontend/tests/native-unread-badge.test.mjs`；
   - 同步更新 `docs/development/BUILD.md`、`docs/development/TESTING.md` 与 `docs/plans/CURRENT.md`。

## 3. 验证结果与未验证事项

- **自动化验证**：所有新增与修改源码文件均 `<= 200` 行；本地执行 `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64/amd64 go vet/build -tags "production,purego"` 与完整 `task verify` 全部通过（Wails TS 绑定、`gofmt`、`prettier`、`eslint`、`tsc` + Vite 构建、169 项 Node 单测、17 个 Vitest 套件、`go vet`、24 个 Go 测试包及开发版构建），并已对生成的 `99+` 任务栏角标与托盘未读红点 PNG 做像素级预览核验。
- **未验证事项**：尚未在真实 macOS 物理机 Dock 与 Windows 桌面会话中人工点按切换系统深浅色与锁屏观察动效（后续随 PR 的 `verify-macos` + `verify` CI 及日常测试包人工核验）。