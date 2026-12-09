# 新增 Linux 桌面端支持（#47）

- 状态：Completed（实现提交 `3e956d7`，全量门禁、三端交叉编译与双架构 DEB 打包校验全部通过，通过 PR 合入 `dev`）
- 原始需求：[Issue #47](https://github.com/mibgb65-cloud/OmniMail-APP/issues/47)（能搞个 linux 版么 佬）
- 范围：
  - Linux 原生系统集成：[secret_linux.go](../../../../../../internal/security/secret_linux.go)、[secret_dbus_linux.go](../../../../../../internal/security/secret_dbus_linux.go)、[notify_linux.go](../../../../../../notify_linux.go)、[disk_space_linux.go](../../../../../../disk_space_linux.go)、[platform_linux.go](../../../../../../platform_linux.go)、[autostart_other.go](../../../../../../autostart_other.go)、[instance_startup.go](../../../../../../instance_startup.go)、[window_chrome.go](../../../../../../window_chrome.go)、[window_state.go](../../../../../../window_state.go)。
  - 应用内更新器三平台闭环：[version.go](../../../../../../internal/updater/version.go)、[feed_assets.go](../../../../../../internal/updater/feed_assets.go)、[security.go](../../../../../../internal/updater/security.go)、[checksum.go](../../../../../../internal/updater/checksum.go)、[installer_linux.go](../../../../../../internal/updater/installer_linux.go)、[updater_service.go](../../../../../../updater_service.go)。
  - 前端三平台自适应：[platform.ts](../../../../../../frontend/src/utils/platform.ts)、[updaterPlatformKeys.ts](../../../../../../frontend/src/utils/updaterPlatformKeys.ts)、顶栏与窗口控件、更新弹窗与关于页、Muse Mail 仅限 Windows 提示及中英法律声明。
  - Linux 打包流水线与三端 CI/Release：[package-linux.sh](../../../../../../build/linux/package-linux.sh)、[com.omnimail.desktop.client.desktop.tmpl](../../../../../../build/linux/com.omnimail.desktop.client.desktop.tmpl)、[Taskfile.yml](../../../../../../../Taskfile.yml)、[ci.yml](../../../../../../../.github/workflows/ci.yml)、[release.yml](../../../../../../../.github/workflows/release.yml)。

## 实际改动

- **系统级凭据盒保护**：新增 [secret_linux.go](../../../../../../internal/security/secret_linux.go) 与 [secret_dbus_linux.go](../../../../../../internal/security/secret_dbus_linux.go)，通过 D-Bus 直连 Freedesktop Secret Service（`org.freedesktop.secrets`；无会话守护进程时尝试 `secret-tool`，再平滑降级回退）存取空间主密钥，对齐 Windows DPAPI 与 macOS Keychain。
- **D-Bus 原生通知、真实磁盘空间与自启状态**：
  - [notify_linux.go](../../../../../../notify_linux.go) 接入 Wails v3 `pkg/services/notifications`（D-Bus `org.freedesktop.Notifications` + `notify-send` 兜底），自动落盘浅/深色品牌图标并支持点击通知唤醒主窗口直达邮件；
  - [disk_space_linux.go](../../../../../../disk_space_linux.go) 使用 `unix.Statfs` 返回真实卷可用空间，并通过 Portal Settings / `GTK_THEME` / `gsettings` 探测暗色外观；
  - [autostart_other.go](../../../../../../autostart_other.go) 解析 XDG `~/.config/autostart/*.desktop` 的 `Exec=` 行，准确还原 `--silent-tray` 静默驻留偏好。
- **原生窗口外壳与零 CGO 构建**：
  - [instance_startup.go](../../../../../../instance_startup.go) 配置 `LinuxOptions`（`DisableQuitOnLastWindowClosed: true`、`ApplicationID` / `ProgramName: "com.omnimail.desktop.client"` 对齐 Wayland/X11 `.desktop` 图标分组）；
  - [window_chrome.go](../../../../../../window_chrome.go) 在 Linux 启用系统原生窗口装饰（避免 Wayland/GTK 无边框缩放与阴影缺失）与 `WebviewGpuPolicyOnDemand`；
  - [Taskfile.yml](../../../../../../../Taskfile.yml) 统一注入 `CGO_ENABLED=0` 与非 Windows 平台的 `purego` 标签，在无 C 编译头的 Linux 主机上同样可直接执行 `task build` / `task verify`。
- **更新器与前端三端闭环**：`internal/updater` 与前端统一支持按架构匹配 `OmniMail-linux-{amd64,arm64}-vX.Y.Z[.beta.N|.alpha.N].deb`、执行 SHA-256 强校验并通过 `xdg-open` 唤起系统软件安装器或定位目录；顶栏在 Linux 下自动隐藏自绘 Win32 窗口按钮，Muse Mail 明确展示仅支持 Windows WebView2 提示。
- **双架构 DEB 打包与三平台 Release**：新增 [package-linux.sh](../../../../../../build/linux/package-linux.sh)（使用 `wails3 tool package` 内置纯 Go nFPM 打包器，将预发布版本规范映射为 `1.2.0~alpha.N` / `1.2.0~beta.N`，打包 `/usr/bin/omnimail`、`.desktop` 协议关联与 Hicolor 图标）；[ci.yml](../../../../../../../.github/workflows/ci.yml) 新增 `verify-linux` 门禁，[release.yml](../../../../../../../.github/workflows/release.yml) 新增 `build-linux` 并输出包含 `.exe`、`.dmg` 与双架构 `.deb` 四行的统一 `SHA256SUMS.txt`。

## 实际验证

- `task verify` 全绿通过：Wails 绑定（0 警告）、`gofmt`、Prettier、ESLint（0 errors）、TypeScript、Vite 构建、170 个 Node 单测、44 个 Vitest 单测、`go vet ./...` 与全量 Go 包单测（含新增 Linux 外壳、三端更新器匹配与平台识别测试）全部通过。
- Linux 双架构 `.deb` 安装包本地实测生成与 `dpkg-deb` 校验通过：`task package:linux:alpha` 成功产出 `OmniMail-linux-amd64`（10.66 MB）与 `OmniMail-linux-arm64`（9.88 MB）软件包及 `SHA256SUMS.txt`，经 WSL Ubuntu `dpkg-deb --info` / `dpkg-deb --contents` 与 `sha256sum -c` 核验控制头、依赖项、`root/root` 所有权与 `0755 /usr/bin/omnimail` 权限全部合规。
- Linux 与 macOS 纯 Go 交叉校验通过：`linux/amd64`、`linux/arm64`、`darwin/arm64`、`darwin/amd64` 在 `CGO_ENABLED=0` + `-tags "production,purego"` 下 `go vet`、`go test -c` 与 `go build` 全部退出 `0`。
- 脚本语法、链接与文件行数门禁：`bash -n desktop/build/linux/package-linux.sh` 退出 `0`；全量修改/新增 Markdown 相对链接核验通过；全部改动/新增源码及脚本文件均严格 `<= 200` 行。
- **未验证事项**：尚未在真实 Linux Wayland/X11 桌面会话中启动 GUI 窗口实测 WebKit2GTK 渲染、GNOME Keyring 交互解锁与托盘菜单点击。

关联：[产品范围](../../../../../product/PRD.md) · [架构概览](../../../../../architecture/OVERVIEW.md) · [构建与发版](../../../../../development/BUILD.md)
