# 构建与发版打包

## 准备工具

本项目基于 Wails v3 + Go + React + TypeScript（零 CGO，`CGO_ENABLED=0`），支持 64 位 Windows 10/11、macOS 12+（Apple Silicon `arm64` + Intel `amd64` Universal）与主流 Linux 桌面（Debian / Ubuntu `.deb`、Arch Linux `.pkg.tar.zst` 与通用 `.AppImage`，覆盖 `amd64` / `arm64`）。安装 Go 1.27、`.nvmrc` 中的 Node.js 版本（Windows 打包另需 NSIS 3.x `makensis.exe`，macOS 打包使用系统内置 `sips` / `iconutil` / `lipo` / `codesign` / `hdiutil`，Linux `.deb` 与 Arch `.pkg.tar.zst` 直接复用 `wails3 tool package` 内置 nFPM 引擎，`.AppImage` 使用 `mksquashfs` 与锁定摘要的 `type2-runtime`，运行态动态加载宿主机 `gtk3` 与 `webkit2gtk-4.1`）后，准备开发工具：

```powershell
npm install -g pnpm@12.6.0
CGO_ENABLED=0 go install github.com/go-task/task/v3/cmd/task@v3.53.1
# Windows / macOS:
CGO_ENABLED=0 go install -tags "purego" github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
# Linux (免 C 编译头):
# CGO_ENABLED=0 go install -tags "purego,gtk3" github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 doctor
```

确保 Go 工具安装目录（`GOBIN` 或 `GOPATH\bin`）在 `PATH` 中，且系统已安装 Microsoft Edge WebView2 Runtime。

## macOS 原生外壳与图标

macOS 上同样使用上表的 `task build` / `task verify`；外壳由 `desktop/window_chrome.go` 统一切换，无需额外构建标签：

- **窗口外壳**：`applyMacWindowChrome` 在 `mainWindowOptionsForOS` 的 `if isMac` 分支内把窗口设为 `Frameless: false` + `Mac.TitleBar: application.MacTitleBarHidden`，保留系统原生红绿灯、圆角、阴影与双击缩放，并留出 30pt 的 `Mac.InvisibleTitleBarHeight` 拖拽区；Windows / Linux 仍走无边框窗口 + 自绘窗口控件。`application.MacWindow` 在所有平台都是普通结构体字段，因此该函数不按平台拆分文件，`window_chrome_test.go` 也是跨平台测试，Windows / Linux 的 `go test ./...` 同样能校验 darwin 分支参数。
- **不启用窗口级材质**：这里刻意不设置 `Mac.Backdrop` / `Mac.LiquidGlass`。Wails 一旦走 `NSGlassEffectView` 分支，会把 `WKWebView` 重新挂到玻璃层并对整个图层开启位图光栅化，文字按位图放大后会发虚；同时页面本身的不透明底色会盖住玻璃层，观感只会整体发灰。页面保持不透明是当前取舍。
- **自适应品牌图标与未读角标**：macOS 同时内嵌 `desktop/build/darwin/appicon.png` 与 `appicon-dark.png`（1024×1024 画布、824×824 内容，四周留白符合 Apple 图标网格），启动及监听系统外观变更事件时动态切换浅/深色 Dock 与状态栏图标，并通过纯 Go `dock.New()` 同步精确收件箱未读角标（`0` 或 PIN 锁屏自动清除）；Windows 同时内嵌 `desktop/build/appicon.png` 与 `appicon-dark.png`（512×512 RGBA），同步系统托盘浅/深色图标（有未读时叠加右上角未读红点）、主窗口 `WM_SETICON` 以及任务栏 `ITaskbarList3::SetOverlayIcon`（`1~99` / `99+`）。打包脚本 `desktop/build/darwin/package-darwin.sh` 的 `ICON_SRC` 继续指向 `build/darwin/appicon.png` 生成 `.icns`。
- **界面细节**：`desktop/frontend/src/styles/macos.css` 在 `html[data-platform="darwin"]` 下调整外壳留白、顶栏贴边、面板圆角与阴影、选中态内描边；红绿灯避让仍由 `topbar.css` 的 `--topbar-mac-inset` 控制，Windows 布局完全不受影响。

## 日常开发与质量验证命令

从仓库根目录执行：

```powershell
task setup       # 安装锁定的 Go 模块与前端依赖
task dev         # 启动原生桌面窗口与 Vite 热更新，Ctrl+C 停止
task build       # 单独构建开发版 EXE（desktop/bin/omnimail-dev.exe），不启动窗口
task run         # 运行已构建的开发版 EXE
task verify      # 执行格式检查、Lint、TypeScript 检查、前端构建、前端与 Go 单测、go vet 与编译
```

Windows 开发构建使用独立进程名 `omnimail-dev.exe` 和主窗口标题 `OmniMail · 开发版`，便于与安装版及后台桥接进程区分。两者共用单实例保护，启动开发窗口前请先退出已有主窗口。

## Windows x64 生产发版与三轨版本号体系

打包脚本 `desktop/build/windows/package-windows.ps1` 采用单一来源版本号注入，严格对齐环境分支与三轨版本规范：

| 对应分支 | 轨道 | 标签格式示例 | 输出安装包名 | 通道 (`ReleaseChannel`) | PE 四段版本 | 线上打包策略 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `dev` | 本地开发版（Alpha） | `v1.2.0-alpha.1` | `OmniMail-windows-Setup-v1.2.0.alpha.1.exe` | `alpha` | `1.2.0.1` | **仅本地打包测试**，线上忽略不打包 |
| `test` | 测试预发版（Beta） | `v1.2.0-beta.1` | `OmniMail-windows-Setup-v1.2.0.beta.1.exe` | `beta` | `1.2.0.1` | 推送标签且提交属于 `test` 时自动发布 Pre-release |
| `prod` | 正式生产版（Stable） | `v1.2.0` | `OmniMail-windows-Setup-v1.2.0.exe` | `stable` | `1.2.0.0` | 推送标签且提交属于 `prod` 时自动发布 Latest Release |

### 一键本地打包命令

```powershell
# 1. 构建本地开发验证版（dev 分支本地自测，默认 v0.0.1-alpha.1）
task package:windows:alpha
task package:windows:alpha VERSION=v1.2.0-alpha.1

# 2. 构建 Beta 测试版（默认 v0.0.1-beta.1）
task package:windows:beta
task package:windows:beta VERSION=v1.2.0-beta.1

# 3. 构建正式生产版（默认 v0.0.1）
task package:windows:stable
task package:windows:stable VERSION=v1.2.0
```

### 5 步打包流水线与产物

1. 生成最新 Wails v3 TypeScript 绑定；
2. 执行前端 `tsc --noEmit` 与 Vite 生产压缩打包；
3. 动态生成临时 PE 版本描述并调用 `wails3 generate syso` 嵌入多尺寸图标与版本信息（构建后自动清理临时文件，不污染 Git 模板）；
4. 纯 Go 生产编译（`CGO_ENABLED=0`、`-tags production`、`-ldflags "-s -w -H windowsgui -X main.AppVersion=... -X main.ReleaseChannel=... -X main.BuildTime=..."`；若存在环境变量或本地未入库的 `.env.oauth.local`，自动注入 `GOOGLE_OAUTH_CLIENT_ID` / `GOOGLE_OAUTH_CLIENT_SECRET` / `OUTLOOK_OAUTH_CLIENT_ID`），并对内层主程序 `OmniMail.exe` 执行 `CN=OmniMail` Authenticode 代码签名与时间戳固化；
5. 调用 `makensis /WX`（零警告门禁）按版本号创建独立目录 `dist/release/<Version>/`，输出对应版本的 Unicode High-DPI 交互式安装向导（`LZMA /SOLID`），先对安装包执行 `CN=OmniMail` 数字签名（公开验证证书位于 `desktop/build/windows/OmniMail-CodeSigning.cer`），再计算最终 `SHA256SUMS.txt`。

每次发版均输出至对应版本名的独立目录 `dist/release/<Version>/`（例如 `dist/release/v0.0.1/` 或 `dist/release/v1.2.0-beta.1/`）：

- `OmniMail-windows-Setup-vX.Y.Z.exe`（或 `.beta.N.exe` / `.alpha.N.exe`）：NSIS 交互式安装包（含 Windows 10/11 x64 检测、WebView2 Runtime 检测、运行中托盘实例温和退出保护、[LICENSE](../../../LICENSE) 开源协议页、当前用户/所有用户模式、程序目录与本地空间数据目录分离校验、可选开机自启与 `--silent-tray` 静默托盘驻留、安全注册 `mailto:` / `.eml` / `.ics` 默认邮件客户端能力，以及默认保留本地数据的安全卸载页）。
- `SHA256SUMS.txt`：该版本安装包 `.exe` 的 SHA-256 校验值。

本地 Windows 签名会优先复用当前用户证书库中有效、带私钥及代码签名用途的 `CN=OmniMail` 证书。不自动修改证书信任；自签名 Alpha 在未信任该证书的机器上可能显示发布者不受信任。

### 自动化与企业静默部署参数

安装向导支持标准静默与路径覆盖参数：

```powershell
OmniMail-windows-Setup-v0.0.1.exe /S /CurrentUser /INSTDIR="C:\Apps\OmniMail" /DATADIR="D:\OmniMailData"
```

## macOS Universal 通用包（`.dmg`）打包流水线

脚本 [`desktop/build/darwin/package-darwin.sh`](../../build/darwin/package-darwin.sh) 与 [`desktop/build/darwin/Info.plist.tmpl`](../../build/darwin/Info.plist.tmpl) 在 macOS 12+ 上构建同时支持 Apple Silicon（`arm64`）与 Intel（`amd64`）的单文件 Universal `.dmg`：

```bash
# 1. 本地开发验证包（默认 v0.0.1-alpha.1）
task package:macos:alpha VERSION=v1.2.0-alpha.1

# 2. Beta 测试预发包（默认 v0.0.1-beta.1）
task package:macos:beta VERSION=v1.2.0-beta.1

# 3. 正式生产版通用包（默认 v0.0.1）
task package:macos:stable VERSION=v1.2.0
```

### 5 步 macOS 打包与签名公证槽位

1. 生成 Wails TypeScript 绑定并执行前端 `pnpm --dir frontend build`；
2. 使用 `sips` + `iconutil` 从 `desktop/build/appicon.png` 动态合成全套 Retina 图标 `icon.icns`；
3. 以 `CGO_ENABLED=0` + `-tags "production,purego"` 分别编译 `darwin/arm64` 与 `darwin/amd64`，通过 `lipo -create` 合成 Universal 二进制并校验双架构同时存在；
4. 组装 `OmniMail.app`（注册 `mailto` URL Scheme 与 `.eml` / `.ics` 文档类型）：未配置 `APPLE_CERT_P12_BASE64` 时默认执行 `codesign --force --deep --sign -` Ad-hoc 本地签名，配置证书环境变量时自动导入临时钥匙串签入 Developer ID；
5. 创建含 `/Applications` 拖拽软链接的 `UDZO` 压缩卷宗 `dist/release/<Version>/OmniMail-macos-universal-<pkgVer>.dmg`（若配置 `APPLE_NOTARY_KEY_ID` 等变量则自动执行 `notarytool` 公证与 `stapler` 装订），并写入或合并 `SHA256SUMS.txt`（线上 GitHub Actions `release.yml` 并行构建三平台后生成包含 `.exe`、`.dmg` 与 Linux 双架构三格式共八行的统一 `SHA256SUMS.txt`）。

> [!TIP]
> 开源免证书 Ad-hoc 构建首次在 macOS 上打开若遇 Gatekeeper 提示「已损坏 / 无法验证开发者」，执行以下命令即可清除隔离标记：
> ```bash
> xattr -cr /Applications/OmniMail.app
> ```

## Linux 双架构多格式（`amd64` / `arm64` `.deb` · `.pkg.tar.zst` · `.AppImage`）打包流水线

脚本 [`desktop/build/linux/package-linux.sh`](../../build/linux/package-linux.sh)、[`desktop/build/linux/build-linux-packages.sh`](../../build/linux/build-linux-packages.sh)、[`desktop/build/linux/AppRun`](../../build/linux/AppRun) 与 [`desktop/build/linux/com.omnimail.desktop.client.desktop.tmpl`](../../build/linux/com.omnimail.desktop.client.desktop.tmpl) 采用 `CGO_ENABLED=0` + `-tags "production,purego,gtk3"` 纯 Go 零 CGO 模式，单次编译即可同时输出 Debian/Ubuntu `.deb`、Arch Linux `.pkg.tar.zst` 与跨发行版 Type 2 `.AppImage`（详见 [ADR-003](../decisions/ADR-003-linux-package-formats.md)）：

```bash
# 1. 本地开发验证包（默认同时构建 amd64+arm64 与全部三种格式；也可传 ARCH=amd64 FORMAT=deb,archlinux）
task package:linux:alpha VERSION=v1.2.0-alpha.1

# 2. Beta 测试预发包
task package:linux:beta VERSION=v1.2.0-beta.1

# 3. 正式生产版软件包
task package:linux:stable VERSION=v1.2.0
```

- **产物与规范版本映射**：
  - Debian / Ubuntu：`OmniMail-linux-{amd64,arm64}-<pkgVer>.deb`（内部 Debian `Version` 映射为 `1.2.0~alpha.N` / `1.2.0~beta.N`，支持 `sudo apt install ./OmniMail-*.deb`）；
  - Arch Linux：`OmniMail-linux-{amd64,arm64}-<pkgVer>.pkg.tar.zst`（内部 `.PKGINFO` 架构映射为 `x86_64` / `aarch64`，预发布 `pkgver` 映射为符合 `vercmp` 升序规范的无连字符 `1.2.0alphaN-1` / `1.2.0betaN-1`，声明 `gtk3` 与 `webkit2gtk-4.1` 依赖，支持 `sudo pacman -U ./OmniMail-*.pkg.tar.zst`）；
  - 通用 Linux AppImage：`OmniMail-linux-{amd64,arm64}-<pkgVer>.AppImage`（基于锁定 SHA-256 的 `type2-runtime` 与 `mksquashfs -comp zstd` 合成，免构建机 FUSE，`AppRun` 内置宿主机共享库预检提示并避免遮蔽系统 GSettings Schema）。
- **桌面环境、运行时依赖与更新适配**：系统包安装 `/usr/bin/omnimail`、`/usr/share/applications/com.omnimail.desktop.client.desktop`（AppImage 内使用相对 `Exec=omnimail %U`）及 Hicolor 图标；运行期动态加载系统 `gtk3` 与 `webkit2gtk-4.1`（兼容 `4.0`），应用内更新器自动按 `$APPIMAGE`、Arch `pacman` 与 Debian `dpkg` 运行形态匹配对应后缀并执行 `SHA256SUMS.txt` 强校验。

## 常见问题

- 只想在浏览器预览前端界面：先运行 `task setup` 和 `task bindings`，再运行 `pnpm --dir desktop/frontend dev`。
- Go 提示 `frontend/dist` 不存在：先运行 `task build` 或 `task test`，避免在干净检出时直接裸跑 `go build`。
- 前端找不到绑定：运行 `task bindings`（`desktop/frontend/bindings/` 由 Wails 自动生成，不手改）。
