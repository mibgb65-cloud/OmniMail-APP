# TASK-20261208-003 Issue #107 桌面端 UI 与文案改进

- **状态**：Completed
- **创建日期**：2026-12-08
- **完成日期**：2026-12-08
- **关联 Issue**：`mibgb65-cloud/OmniMail-APP#107`
- **实现提交**：`88c0257`（`feat/issue-107-ui-copy-and-gfm`，全量 `task verify` 通过）

## 实际改动

### 1. Windows 11 一体式顶栏与原生窗口操作栏深度适配（方向 A）
- **Go 外壳与主题同步**：
  - `desktop/window_chrome.go`：新增 `applyWindowsWindowChrome`，保留 `Frameless = true` 与原生装饰，开启 Wails v3 `NonClientRegionSupport` 与 `WebView2CompositionHosting`，并按解析主题同步 `opts.Windows.Theme`；
  - `desktop/window_state.go`：在 Windows 分支接入 `applyWindowsWindowChrome`；
  - `desktop/platform_windows.go`：主题切换时同步调用 `w32.SetTheme`；
  - `desktop/window_chrome_test.go`：补齐 Windows 非客户区与主题映射单测。
- **前端 Win11 顶栏与三键**：
  - `desktop/frontend/src/components/shell/WindowControls.tsx`：采用 10px Fluent 精细矢量字形、支持最大化/向下还原双图标切换、同步 `data-window-maximised` / `data-window-focused` 状态，并移除最大化按钮自定义 Tooltip 防遮挡 Win11 Snap Layouts；
  - `desktop/frontend/src/styles/windows.css`（于 `main.tsx` 引入）：仅在 `html[data-platform="windows"]` 下让顶栏与主工作区画布（`--bg-canvas`）融为一体、去掉底部横线分隔并微调与下方卡片间距，搜索框与常态同步状态使用卡片底色突出层次，三键保持 46px 贴顶热区、`--wails-non-client-region: minimize | maximize | close`、标准红底白字关闭态（`#c42b1c` / `#b22417`）与窗口失焦柔化；
  - `desktop/frontend/src/styles/topbar.css`：为拖拽区与交互子元素补充标准 `app-region: drag / no-drag`，确保 WebView2 原生 `GetNonClientRegionAtPoint` 精确命中标题栏空白区且不拦截按钮/搜索框。

### 2. 左侧功能区支持手动折叠与拖拽调整宽度
- `desktop/frontend/src/components/shell/useSidebarLayout.ts`：管理手动折叠态、`180px ~ 320px` 拖拽宽度、双击恢复默认宽、`localStorage` 持久化及 `Ctrl+B` / `Cmd+B` 快捷键（输入框内不触发）；
- `desktop/frontend/src/components/shell/SidebarResizeHandle.tsx` 与 `desktop/frontend/src/styles/sidebar-resize.css`：在展开态侧栏右缘提供无障碍 `role="separator"` 拖拽手柄与键盘微调；
- `desktop/frontend/src/components/shell/Sidebar.tsx`、`SidebarIconRail.tsx`、`desktop/frontend/src/App.tsx`、`desktop/frontend/src/components/ai/useAiPanelResize.ts`、`desktop/frontend/src/styles/responsive-laptop.css`：接入收起/展开按钮、窄图标栏复用、笔记本断点动态变量支持以及右侧 AI 面板宽度联动；
- 补充中英双语词条（`i18n/{zh,en}/sidebarAccounts.ts`）与快捷键列表说明（`settingsDefaults.ts`、`docsAndShortcutsEn.ts`）。

### 3. 设置新增「邮件列表样式」开关（卡片 / 分隔线列表）
- `desktop/internal/config/types.go`、`defaults.go`、`mail_list_style.go`、`profiles_store.go`、`mail_list_style_test.go`：新增 `mailListStyle` 配置项（默认 `"card"`，仅放行 `"card" | "divider"` 白名单，兼容旧配置自动回落）；重新生成 Wails TS 绑定；
- `desktop/frontend/src/types/settings.ts`、`settingsDefaults.ts`、`settingsMapper.ts`、`AppearanceCard.tsx`：在「设置 → 常规 → 外观与排版」新增「邮件列表样式（卡片 / 分隔线）」分段切换；
- `desktop/frontend/src/styles/mail-list-divider.css`：通过 `.app-shell[data-mail-list-style="divider"]` 提供通栏细分隔线高密度模式（含左侧 3px 品牌选中指示条、紧凑密度协同与浅/深主题适配），不改动默认卡片样式。

### 4. 顶栏同步状态降噪与高频界面文案精简
- `desktop/frontend/src/state/syncChipModel.ts`、`TopBarSyncChip.tsx`、`styles/topbar.css`：`healthy`（所有邮箱已同步）常态收拢为轻量圆点图标按钮，完整状态与 `Ctrl+R` 提示收敛至 Tooltip；同步中、刚完成、离线、异常及无账号保持短文本展开；
- 参照 `oil-tone` 精简 `i18n/{zh,en}/overlaysSecondary.ts`、`settingsGeneral.ts` 与 `zh/commonAndShell.ts` 中裸露底层术语（如 `SQLite`、`DPAPI`、`--silent-tray`、`IMAP 区间合并`、`bootstrap.json`）与冗长说明。

## 验证结果

> 注：本机 `pnpm` shim 未绑定当前 Node 22.19 版本，除 `pnpm install` 外，其余 `task verify` 全套门禁已按 `Taskfile.yml` 逐项执行通过。

- `task bindings`：通过（416 Packages, 14 Services, 210 Methods, 158 Models）
- `gofmt -l .` / `go vet ./...` / `go test ./...`：全部包通过（含新增 `TestWindowsMainWindowKeepsFramelessChrome` 与 `TestMailListStyleDefaultsAndPatchValidation` / `TestLoadProfileSettingsNormalizesInvalidMailListStyle`）
- `prettier --check .` / `tsc --noEmit` / `eslint .`：通过（0 errors）
- `vite build --minify false --mode development` + `task go:build`：开发版前后端构建通过
- `node --experimental-strip-types --test`：179/179 通过（含新增 `syncChipModel.test.ts`）
- `vitest run --config vitest.config.ts`：56/56 测试文件、103/103 用例通过（含新增 `spec/issue107-shell-and-appearance.spec.tsx`）
- 手写源码行数复核：所有新增与修改文件均 `<= 200` 行

## 未在自动化环境验证的事项（需本地 Windows 11 真机复核）

- 开启 `WebView2CompositionHosting` 后的真机交互：悬停最大化弹出 Win11 Snap Layouts、顶栏右键原生系统菜单、中文 IME 候选框定位、向写信窗拖放文件附件、系统托盘隐藏/恢复与 125%/150% DPI 三键命中区；
- 浅/深主题下「分隔线列表」与侧栏拖拽调宽的实际视觉观感。
