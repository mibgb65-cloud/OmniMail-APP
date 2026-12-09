# 修复 macOS 与 Windows 系统通知未显示 OmniMail 品牌图标

- 状态：Completed（实现提交 `a428d6a`，自动化验证与跨平台交叉编译全部通过，准备通过 PR 合入 `dev`）
- 原始需求：
  - [Issue #42](https://github.com/mibgb65-cloud/OmniMail-APP/issues/42)：macOS 系统通知横幅左侧显示通用/脚本样式图标，未显示 OmniMail 品牌图标。
  - 用户补充反馈：Windows 通知中心与弹窗同样缺失 OmniMail 品牌图标（分组顶部显示默认线框图标，弹窗正文左侧未显示品牌图标）。
- 范围：
  - macOS 系统通知发送、权限申请与点击回调（`desktop/notify_darwin.go`、`desktop/notify_darwin_test.go`、`desktop/platform_darwin.go`）。
  - Windows 系统通知 AUMID 图标注册、深浅色外观图标落盘、Toast `appLogoOverride` 以及 NSIS 卸载清理（`desktop/notify_windows.go`、`desktop/notify_icon_windows.go`、`desktop/notify_windows_test.go`、`desktop/platform_windows.go`、`desktop/build/windows/installer/omnimail-assoc.nsh`）。

## 实际改动

- **macOS 原生通知迁移**：
  - [notify_darwin.go](../../../../../../notify_darwin.go) 改用 Wails `v3.1.0` 内置的 `pkg/services/notifications`（底层直连 `UNUserNotificationCenter`，支持 `purego` + `CGO_ENABLED=0`），在 [platform_darwin.go](../../../../../../platform_darwin.go) 的 `ApplicationDidFinishLaunching` 阶段初始化（不通过 `app.RegisterService` 暴露给前端，避免污染 TS 绑定及裸二进制开发态崩溃）。
  - 发送前通过独立互斥锁串行检查并请求通知授权，拒绝时返回明确引导文案；每条通知分配唯一 ID，并将不透明路由 ID（`profileId`/`accountId`/`mailId`）写入 `UserInfo`，点击通知时唤醒窗口并通过 `forwardLaunchIntent` 定位邮件；非 `.app` 打包开发态优雅降级回 `osascript`。
- **Windows 通知品牌图标修复**：
  - 新增 [notify_icon_windows.go](../../../../../../notify_icon_windows.go)，将内嵌浅/深色品牌 PNG 幂等落盘至持久化目录 `%LOCALAPPDATA%\OmniMail\toast-icon-{light|dark}.png`，同步写入 `HKCU\Software\Classes\AppUserModelId\OmniMail` 的 `IconUri` 与 `IconBackgroundColor="00000000"`，并在 [platform_windows.go](../../../../../../platform_windows.go) 主题切换时联动更新。
  - [notify_windows.go](../../../../../../notify_windows.go) 在注册 AUMID 时同步写入图标键值，并在 `ToastGeneric` XML 中附带 `<image placement="appLogoOverride" src="..."/>`，修复通知中心分组顶部图标与弹窗正文左侧品牌图标。
  - [omnimail-assoc.nsh](../../../../../../build/windows/installer/omnimail-assoc.nsh) 卸载宏补充清理 `HKCU\Software\Classes\AppUserModelId\OmniMail`。

## 实际验证

- `task verify` 全量通过：Wails 绑定、`gofmt`、Prettier、ESLint（仅保留既有 MCP Hook 依赖警告，0 errors）、TypeScript、前端构建、170 个 Node 单测、39 个 Vitest 单测、`go vet`、全量 `go test`（含新增 Windows 图标落盘、Toast `appLogoOverride` XML 与 WinRT 加载单测）。
- macOS 纯 Go 交叉校验通过：`CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet -tags "production,purego" ./...`、`go test -c -tags "purego" .` 以及 `arm64`/`amd64` 双架构 `go build -tags "production,purego"` 均退出 0。
- NSIS 预处理器校验通过：`makensis /PPO desktop\build\windows\installer\omnimail.nsi` 退出 0。
- 单文件行数核查：所有改动文件均在 200 行以内（最大 `desktop/notify_darwin.go` 187 行）。
- **未验证事项**：未启动 GUI，也未在真实 macOS `.app` Bundle 与 Windows 11 通知中心中执行真机弹窗视觉验收（需打包/运行后实测观察；Windows 覆盖更新后如通知中心顶部仍有旧缓存，重新触发通知或切换主题/重开通知中心即可刷新）。

关联：[架构说明](../../../../../architecture/OVERVIEW.md)
