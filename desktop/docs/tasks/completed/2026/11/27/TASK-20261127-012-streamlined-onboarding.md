# TASK-20261127-012：精简首次启动欢迎首屏（方案 B · Issue #12），消除 NSIS 安装期重复配置并打通单一数据源

- **状态**：`Completed`
- **日期**：`2026-11-27`
- **实现提交**：`b100caf`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.3`（`dist/release/v0.0.2-alpha.3/OmniMail-windows-Setup-v0.0.2.alpha.3.exe`，`7.44 MB`，PE `0.0.2.3`，SHA-256：`940cf806fc3b13d1df9fb4a8b03d622120aa0f32381b7839456851028d7901a6`，未发布线上 Release）
- **关联问题**：`https://github.com/mibgb65-cloud/OmniMail-APP/issues/12`
- **设计稿基准**：`E:\go\高保真设计图\OmniMail\OmniMail-redesign.fig`（`page_id: 1717573011:18181`，亮色 `1758203748:5831` / 暗色 `1758203748:5980`）

## 1. 背景与根因

1. 用户在 NSIS 安装向导已设置本地数据目录、开机自启与静默驻留托盘，首次打开桌面端时又在 `OnboardingInitCard.tsx` 重复询问数据目录、关闭窗口最小化托盘与开机自启。
2. NSIS 全新安装未把组件页选择的自启/静默托盘及向导语言写入初始 `preferences.json`；且 `desktop_service.go` 中 `UpdateDesktopPreferences` 与 `CompleteInitialSetup` 调用了写死 `silentToTray = false` 的 `syncSystemAutostart`，会覆写安装器写入的 `--silent-tray` 参数。
3. 首屏 `OnboardingHero.tsx` 与 `OnboardingScreen.tsx` 仍存在硬编码 `0.1.0` / `OmniMail 0.1` 版本号，且《用户协议》与《隐私政策》拆成两行勾选。

## 2. 实际改动摘要

- **NSIS 安装器（`desktop/build/windows/installer/omnimail-sections.nsh`）**：
  - 在 `SecAutostart`、`SecSilentTray`、`SecProtocols` 之后新增隐藏收尾节 `Section -WriteInitialPrefs`：仅当 `"$SelectedDataDir\preferences.json"` 不存在时，读取组件页勾选状态与 `$LANGUAGE` 写入初始 `preferences.json`（老用户覆盖安装绝不覆盖既有偏好），同时保留 `bootstrap.json` 既有判定逻辑。
- **Go 后端（`desktop/`）**：
  - 新增 `autostart.go`、`autostart_windows.go`、`autostart_other.go`：实现纯函数 `parseAutostartCommand` 与平台感知的 `detectSystemAutostartState`（Windows 优先读取 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\OmniMail` 精确识别 `--silent-tray`，缺失时回退 `app.Autostart.IsEnabled()`）。
  - 修改 `desktop_service.go`：`GetBootstrapState` 冷启动同步识别注册表自启与 `--silent-tray` 状态；`UpdateDesktopPreferences` 与 `CompleteInitialSetup` 全部改调 `syncSystemAutostartWithMode`，并在 `tray_and_instance.go` 中移除丢失 `silentToTray` 的旧 `syncSystemAutostart`。
  - 修改 `storage_commit.go`：`commitInitialSetup` 在 `rawDataDir` 为空或与当前目录一致时不触发目录复制或迁移钩子，并通过 `mergeOnboardingAppearancePrefs` 确保仅更新欢迎屏外观与语言，完整保留已落盘的 `CloseToTray`、`LaunchAtStartup`、`SilentStartToTray`、`AutoCheckUpdates`、`UpdateChannel`。
- **React 前端、样式与双语词条（`desktop/frontend/`）**：
  - 重构 `OnboardingInitCard.tsx`（84 行）：移除数据目录输入框、浏览按钮与托盘/自启复选框，改为 `.onboarding-ready-strip` 只读绿色就绪摘要条 + 外观主题/显示语言轻卡。
  - 重构 `OnboardingScreen.tsx`（199 行）与 `OnboardingHero.tsx`（88 行）：合并单行《用户协议》与《隐私政策》勾选；未勾选点击右上角「直接进入工作台」时触发 `onboarding-legal-attention` 240ms 边框脉冲与轻提示 Toast；首屏左上方胶囊与右下角加密角标统一动态读取 `updateStore.buildInfo.version`。
  - 更新 `pages.css`（181 行，将通讯录表格样式拆分至 `contact-directory-table.css` 82 行并在 `main.tsx` 引入），严格复用 `tokens.css` 双色变量并补充 `@media (prefers-reduced-motion: reduce)` 无位移降级；同步更新中英文 `zh/onboarding.ts` 与 `en/onboarding.ts`。
- **单测与文档**：
  - 后端：在 `desktop_service_test.go`（195 行，原存储迁移单测抽离至 `storage_migration_test.go` 59 行）新增 `TestInitialSetupPreservesInstallerPrefsAndAutostartCmdParser`。
  - 前端：新增 `tests/onboarding-streamlined.test.mjs`（79 行）。
  - 文档：更新 `docs/architecture/OVERVIEW.md` 中窗口与首次启动数据透传说明。

## 3. 验证结果

- `task verify`：通过（Wails bindings、`gofmt`、Prettier、ESLint、前端构建与测试、`go vet ./...`、`go test ./...`、Go 开发构建全绿）。
- `makensis /WX /INPUTCHARSET UTF8 ... desktop/build/windows/installer/omnimail.nsi`：零警告通过。
- `cd desktop && go vet ./... && go test . ./...`：全绿通过。
- `cd desktop/frontend && npm run typecheck && npm test && npm run build`：通过（145 项 Node 单测 + 4 项 Vitest 组件测试全绿）。
- 行数门禁：所有新增与修改源码/测试文件均 `<= 200` 行（最高 `OnboardingScreen.tsx` 199 行、`AboutVersionCard.tsx` 197 行）。
- 本地更新包构建：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.3` 生成 `CN=OmniMail` 数字签名的安装包及 `SHA256SUMS.txt`，供本地更新实测。
- 未验证事项：未由代理直接运行 NSIS GUI 向导交互点击及桌面窗口冷启动视觉走查，交由用户在本地安装 `v0.0.2-alpha.3` 实测。
- 关联文档：[产品范围](../../../../../product/PRD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。
