# TASK-20261130-001：修正 macOS Dock 图标尺寸、原生外壳细节与主视图切换动效

- **状态**：`Completed`
- **日期**：`2026-11-30`
- **分支**：`feat/macos-liquid-glass-and-motion`（基于 `origin/dev`）
- **验证**：`task verify` 全绿（159 项前端测试 / 180 个 Go 测试包，详见第 3 节）

## 1. 背景与决策

1. **Dock 图标偏大**：macOS 会把图标图稿铺满系统给定的圆角方块，仓库里的 `desktop/build/appicon.png` 是 512×512、内容铺满画布的「Windows 风格」图标，放进 Dock 后比相邻应用明显大一圈。改为单独提供 1024×1024 画布、内容 824×824（四周 100px 留白）的 macOS 图稿，由 `desktop/app_icon_darwin.go` 通过 `go:embed` 注入，Windows / Linux 维持原图。
2. **窗口外壳收敛到一处**：主窗口的 macOS 原生外壳原先散落在 `mainWindowOptionsForOS` 里，改为 `desktop/window_chrome.go` 的 `applyMacWindowChrome`，让「原生红绿灯 + 不透明页面」的取舍有唯一出处，并有单测守着。`application.MacWindow` 在所有平台都是普通结构体字段，因此不按平台拆分文件——`window_chrome_test.go` 也不带 `//go:build darwin`，Windows / Linux 的 `go test ./...` 同样会校验 darwin 分支参数，避免外壳回归只在 macOS 上才被发现。
3. **主视图切换生硬**：收件箱 / 联系人 / Muse / WorkBuddy 之间切换时只有 80ms 的纯淡出，旧视图消失后新视图硬切入场。改为「旧视图淡出下沉 + 新视图按方向轻滑归位」的交叉过渡，时长与缓动统一走 `tokens.css` 的 `--dur-route-enter` / `--dur-route-exit`，并在 `prefers-reduced-motion` 下降级为纯淡入淡出。
4. **刻意不启用窗口级液态玻璃**：Wails 的 `NSGlassEffectView` 分支会把 `WKWebView` 重挂到玻璃层并对整层开启位图光栅化（文字发虚的根因），且页面不透明底色会盖住玻璃层、观感只会整体发灰。因此本轮保持「原生标题栏 + 不透明页面」，不引入半透明材质。

## 2. 实际改动摘要

- **Go 后端**
  - 新增 `desktop/app_icon_darwin.go` / `app_icon_other.go`，`desktop/main.go` 的 `application.Options.Icon` 改用 `appIconForPlatform()`。
  - 新增 `desktop/window_chrome.go`（`macTitleDragRegionHeight = 30`、`applyMacWindowChrome` 设 `Frameless=false` / `Mac.TitleBar = MacTitleBarHidden` / 30pt 拖拽区）；`desktop/window_state.go` 的 `mainWindowOptionsForOS` 在 `if isMac` 分支内调用 `applyMacWindowChrome(&opts)`。
  - 新增 `desktop/build/darwin/appicon.png`（1024×1024、RGBA、内容 824×824）；`desktop/build/darwin/package-darwin.sh` 的 `ICON_SRC` 指向该文件。
- **前端**
  - 新增 `desktop/frontend/src/styles/macos.css`，仅作用于 `html[data-platform="darwin"]`：外壳留白、顶栏贴边（沿用 `--topbar-mac-inset`）、面板圆角与更扩散的阴影、选中态内描边、弹窗圆角。
  - `tokens.css` 新增 `--dur-route-exit: 120ms` / `--dur-route-enter: 320ms`；`keyframes.css` 新增 `omni-route-in` / `omni-route-out` 并删除已无引用的 `omni-route-back`；`layout.css` 用 `--route-shift` 变量区分前进/后退方向；`--route-shift` 只作用在 `.route-main-stage`（退场层是兄弟节点，不继承该变量），因此 `omni-route-out` 只做淡出与轻微缩小，避免两层反向平移互相干扰。
  - `WorkspaceStageSlot.tsx` 的退场计时改为读取 `--dur-route-exit`（兜底 120ms），样式调整后脚本无需同步改动；`motion-theme.css` 补充 `prefers-reduced-motion` 降级。
  - `sidebar.css` / `mail-card.css` 的 hover 与选中态由 `--dur-instant`（100ms）改为 `--dur-fast`（150ms），消除点选时的瞬跳感。
- **文档与测试**
  - `docs/development/BUILD.md` 新增「macOS 原生外壳与图标」；`docs/development/TESTING.md` 新增「macOS 外观与视图切换」手工冒烟；`docs/plans/CURRENT.md` 补充 macOS 原生外壳里程碑。
  - 新增跨平台的 `desktop/window_chrome_test.go`（原生外壳断言：非 Frameless、`MacTitleBarHidden`、30pt 拖拽区、不设置任何窗口级材质；Windows 分支仍为 Frameless 且不写入 macOS 参数）与 `desktop/frontend/tests/macos-native-shell.test.mjs`（样式平台门禁、动效变量唯一来源、Dock 图标尺寸与打包脚本指向）。

## 3. 验证结果

- `task verify` 全绿：`setup` → `bindings`（396 Packages / 11 Services / 148 Methods / 107 Models）→ `format:check`（gofmt + Prettier）→ `frontend:lint` → `frontend:build` → `frontend:test`（159 项，含新增的 `macos-native-shell` 5 项）→ `go:vet` → `go:test`（`omnimail` 及 22 个子包全部 ok，含新增的跨平台外壳单测 `window_chrome_test.go`）→ `go:build`。
- 唯一噪音：`ld: warning: object file ... was built for newer 'macOS' version (27.2) than being linked (11.0)`，与本改动无关。
- 行数门禁：`window_chrome.go` 23 行、`window_chrome_test.go` 68 行、`window_state.go` 196 行、`app_icon_darwin.go` 16 行、`app_icon_other.go` 8 行、`macos.css` 59 行、`macos-native-shell.test.mjs` 174 行，均 `<= 200`。
- 跨平台编译校验：`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go test -tags purego -c .` 与同参数 `go vet ./...` 均通过，确认非 darwin 平台的 `go test ./...` 不再因平台后缀文件缺常量而失败。
- 未验证事项：未在真机重新出包与目视复测（当前环境未执行 `task package:mac`），Dock 图标观感与顶栏贴边效果需打包后确认；Windows 上的布局回归仅由「所有 macOS 规则限定 `html[data-platform="darwin"]`」这一门禁测试保障。

## 4. 关联文档

- [构建与打包指南](../../../../../development/BUILD.md)
- [测试与冒烟](../../../../../development/TESTING.md)
- [Git 与发版工作流](../../../../../development/GIT_WORKFLOW.md)
- [当前状态](../../../../../plans/CURRENT.md)
