# TASK-20261128-001：落地 macOS Universal 通用包（.dmg）流水线与方案 A 原生桌面体验全量适配（Issue #11）

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`475db65`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.4`（`dist/release/v0.0.2-alpha.4/OmniMail-windows-Setup-v0.0.2.alpha.4.exe`，`7.44 MB`，PE `0.0.2.4`，SHA-256：`833e3e5cdca527600bfeed5df2f100ae2900694596ccf050899d804436464e60`，未发布线上 Release）
- **关联问题**：`https://github.com/mibgb65-cloud/OmniMail-APP/issues/11`
- **设计稿基准**：`E:\go\高保真设计图\OmniMail\OmniMail-redesign.fig`（`page_id: 1320496665:16`，亮色 `1758203748:6765` / 暗色 `1758203748:7179`）

## 1. 背景与决策

1. **Universal 单文件 `.dmg` 产物**：统一输出 `OmniMail-macos-universal-vX.Y.Z[.beta.N|.alpha.N].dmg`，通过 `lipo` 合并 `arm64 + amd64` 纯 Go Cocoa 二进制并携带 `/Applications` 拖拽软链接。
2. **Ad-hoc 签名默认启用 + 证书公证槽位预留**：默认执行 `codesign --force --deep --sign -` 并提供 `xattr -cr /Applications/OmniMail.app` 放行说明，同时预留 `APPLE_CERT_P12_BASE64` 与 `APPLE_NOTARY_*` 环境变量槽位。
3. **规避 Wails v3.1.0 红绿灯隐藏陷阱**：在 `darwin` 下设置 `Frameless: false` + `Mac.TitleBar: application.MacTitleBarHiddenInset`，保留系统原生红绿灯与圆角阴影并隐藏标题栏背景文字。

## 2. 实际改动摘要

- **macOS 打包脚本与 CI/CD 双平台扇出**：
  - 新增 `desktop/build/darwin/Info.plist.tmpl`（注册 `mailto` URL Scheme 及 `.eml` / `.ics` 文档类型）与 `desktop/build/darwin/package-darwin.sh`（140 行，`sips` + `iconutil` 生成 `icon.icns`，`CGO_ENABLED=0` 双架构 `purego` 编译 + `lipo -archs` 强校验，Ad-hoc / Developer ID 签名，`hdiutil` UDZO `.dmg` 与 `SHA256SUMS.txt`）。
  - `Taskfile.yml` 新增 `package:mac`、`package:macos:stable`、`package:macos:beta`、`package:macos:alpha`。
  - `.github/workflows/ci.yml` 保留纯文档快通道并新增 `verify-macos`（`macos-15`）；`.github/workflows/release.yml` 重构为 `prepare` -> `build-windows` + `build-macos` -> `publish-release`，汇总生成包含 `.exe` 与 `.dmg` 两行的统一 `SHA256SUMS.txt` 后原子发布 GitHub Release。
- **Go 后端 `darwin` 原生能力与 Updater 适配**：
  - `desktop/version.go` 新增 `Platform` / `Arch` 字段并重生成 Wails TypeScript 绑定。
  - `desktop/window_state.go` 新增 `mainWindowOptionsForOS`；新增 `platform_darwin.go` / `platform_other.go` 挂载原生菜单（`NewAppMenu` / `NewEditMenu` / `NewWindowMenu`）与 `ApplicationShouldHandleReopen` Dock 点击唤醒；`tray_and_instance.go` 在 `darwin` 使用 PNG 托盘图标。
  - 新增 `desktop/internal/security/keychain_darwin.go` 接入 macOS 登录钥匙串保护 `secrets.vault`（3s 超时 + 无头 CI 平滑回退）；新增 `notify_darwin.go` 参数化 `osascript` 隐私通知；新增 `disk_space_darwin.go` 与更新 `diagnostics/disk_other.go`（`unix.Statfs` 真实磁盘空间 + `AppleInterfaceStyle` 深色检测）。
  - `desktop/internal/updater/` 新增 `InstallerAssetFileNameForOS`、`feed_assets.go`（`matchPlatformAssets`）、跨平台 `SanitizeAssetFileNameForOS` / `ParseSHA256SumsForOS` / `ValidateInstallerInTempDirForOS` 及 `installer_darwin.go`（`.app/Contents/MacOS/` 识别、`open <dmg>`、`open -R` Finder 定位），并在 `desktop/updater_service.go` 完成 `.dmg` 挂载闭环。
- **React 前端、样式与中英双语适配**：
  - 新增 `src/utils/platform.ts` 与 `src/state/usePlatformDomSync.ts`，向根文档与壳层注入 `data-platform` 和 `data-fullscreen`。
  - `TopBar.tsx`、`WindowControls.tsx`、`topbar.css`（拆分 `topbar-update.css` 保持单文件 `<= 200` 行）：Mac 下隐藏右上角 `WindowControls`、顶栏避让左侧 76px 红绿灯（全屏平滑收拢至 14px，支持 `prefers-reduced-motion`），搜索框及 `Tooltip` / `ShortcutsTab` / `DesktopExtrasModal` 自动适配 `⌘` / `Option`。
  - 更新流（`useUpdateActions.ts`、`updateProgressHandler.ts`、`TopBarUpdateChip.tsx`、`TopBarUpdatePopoverActions.tsx`、`UpdateFlowModal.tsx`、`UpdateFlowModalBody.tsx`、`AboutVersionCard.tsx`）在 Mac 下禁用 3s 自动静默重启倒计时，切换为「打开 DMG 安装映像」/「在 Finder 中显示」与三步覆盖升级指引；Muse Mail（`addAccountCatalog.ts` / `MuseConnectModal.tsx`）补充 Windows WebView2 平台边界提示；对称更新中英文 `updater.ts` 与 `museMail.ts`。

## 3. 验证结果

- `task verify`：全绿通过（Wails bindings、`gofmt`、Prettier、ESLint、TypeScript、Vite 构建、148 项 Node 单测 + 6 项 Vitest 测试、`go vet ./...`、`go test ./...`、开发构建）。
- 跨平台 `darwin` 静态与交叉编译验证：
  - `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet -tags "production,purego" ./...`：零报错通过。
  - `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -tags "production,purego" -o NUL .`：零报错通过。
- 行数门禁：所有新增与修改源码/测试文件均严格 `<= 200` 行。
- 本地更新包构建：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.4` 输出带 `CN=OmniMail` 签名的安装包及 `SHA256SUMS.txt` 供本地更新验证。
- 未验证事项：未在物理 macOS 设备上执行 `hdiutil` 挂载与 Gatekeeper 实机点击走查（待 `macos-15` Runner 或 Mac 实机验证）。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[Git 与发版工作流](../../../../../development/GIT_WORKFLOW.md)、[产品范围](../../../../../product/PRD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。
