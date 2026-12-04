# 新增 Linux AppImage 与 Arch Linux 打包及更新闭环（#69）

- 状态：Completed（未提交；位于隔离工作树 `.task/issue-69-linux-packages` 分支 `feat/issue-69-linux-packages`）
- 原始需求：[Issue #69](https://github.com/mibgb65-cloud/OmniMail-APP/issues/69)（能否添加 Linux AppImage 和 arch 包；现在 deb 包不太通用）
- 范围：
  - Linux 多格式打包与启动入口：[package-linux.sh](../../../../../../build/linux/package-linux.sh)、[build-linux-packages.sh](../../../../../../build/linux/build-linux-packages.sh)、[AppRun](../../../../../../build/linux/AppRun)、[com.omnimail.desktop.client.desktop.tmpl](../../../../../../build/linux/com.omnimail.desktop.client.desktop.tmpl)、[Taskfile.yml](../../../../../../../Taskfile.yml)。
  - 应用内更新器多格式识别与安全校验：[linux_format.go](../../../../../../internal/updater/linux_format.go)、[version.go](../../../../../../internal/updater/version.go)、[feed.go](../../../../../../internal/updater/feed.go)、[feed_assets.go](../../../../../../internal/updater/feed_assets.go)、[security.go](../../../../../../internal/updater/security.go)、[checksum.go](../../../../../../internal/updater/checksum.go)、[downloader_run.go](../../../../../../internal/updater/downloader_run.go)、[installer_linux.go](../../../../../../internal/updater/installer_linux.go)、[version.go](../../../../../../version.go) 及单测。
  - 前端更新引导与双语文案：[updaterPlatformKeys.ts](../../../../../../frontend/src/utils/updaterPlatformKeys.ts)、[updaterLinuxCopy.ts](../../../../../../frontend/src/utils/updaterLinuxCopy.ts)、[updaterPlatformKeys.test.ts](../../../../../../frontend/src/utils/updaterPlatformKeys.test.ts)、[updaterLinux.ts (zh)](../../../../../../frontend/src/i18n/zh/updaterLinux.ts)、[updaterLinux.ts (en)](../../../../../../frontend/src/i18n/en/updaterLinux.ts)、[useUpdateActions.ts](../../../../../../frontend/src/state/useUpdateActions.ts)、[useUpdateStore.ts](../../../../../../frontend/src/state/useUpdateStore.ts)、[updateProgressHandler.ts](../../../../../../frontend/src/state/updateProgressHandler.ts) 及更新弹窗与关于页组件。
  - CI/Release 流水线与文档架构决策：[ci.yml](../../../../../../../.github/workflows/ci.yml)、[release.yml](../../../../../../../.github/workflows/release.yml)、[ADR-003-linux-package-formats.md](../../../../../decisions/ADR-003-linux-package-formats.md)、[BUILD.md](../../../../../development/BUILD.md)、[GIT_WORKFLOW.md](../../../../../development/GIT_WORKFLOW.md)、[PRD.md](../../../../../product/PRD.md)、[OVERVIEW.md](../../../../../architecture/OVERVIEW.md)、[CURRENT.md](../../../../../plans/CURRENT.md)、[README.md](../../../../../../../README.md)。

## 实际改动

- **单次编译产出三格式双架构 Linux 安装包**：
  - 将 [package-linux.sh](../../../../../../build/linux/package-linux.sh) 拆分为入口脚本与 [build-linux-packages.sh](../../../../../../build/linux/build-linux-packages.sh)，新增 `--format all|deb|archlinux|appimage` 参数（默认 `all`），复用同一次纯 Go 零 CGO 编译产出的 `amd64` 与 `arm64` 二进制；
  - 使用 `wails3 tool package -format archlinux`（nFPM）构建标准 `.pkg.tar.zst`，映射 Arch 官方依赖名（`gtk3`、`webkit2gtk-4.1`）、`x86_64` / `aarch64` 架构标识与无连字符预发布 `pkgver`（如 `0.0.2alpha1-1` / `0.0.2beta5-1`，满足 `vercmp` 升序规范）；
  - 新增轻量 [AppRun](../../../../../../build/linux/AppRun)（检测宿主机 `libgtk-3.so` 与 `libwebkit2gtk-4.1/4.0.so` 缺失时输出各发行版安装提示，并将内置 `usr/share` 置于 `XDG_DATA_DIRS` 末尾防遮蔽宿主机 GSettings Schema），使用锁定 SHA-256 摘要的 `AppImage/type2-runtime`（`20251108`）与 `mksquashfs -comp zstd` 直接合成免构建机 FUSE 的标准 Type 2 `.AppImage`。
- **更新器多形态自动检测与强校验闭环**：
  - 新增 [linux_format.go](../../../../../../internal/updater/linux_format.go)，按 `$APPIMAGE` 环境变量 → `pacman -Qoq` / `/etc/os-release` Arch 家族 → `dpkg-query -S` / `/etc/os-release` Debian 家族自动识别运行形态，未知发行版或便携运行默认回退最通用的 `appimage`，并在远端旧 Release 缺失对应格式时平滑回退可用资产；
  - 扩展 `SanitizeAssetFileNameForOS`、`ValidateInstallerInTempDirForOS` 与 `ParseSHA256SumsForOS` 安全支持复合后缀 `.pkg.tar.zst`、`.AppImage` 与 `.deb`；`.AppImage` 通过 SHA-256 校验落盘后自动设置 `0755` 可执行权限；
  - `AppBuildInfo` 新增 `packageType` 字段，前端更新浮层、弹窗、Toast 与「设置 → 关于」按实际 Linux 包形态（AppImage / Arch / DEB）动态展示差异化中英双语升级步骤。
- **CI / Release 与架构决策文档同步**：
  - [ci.yml](../../../../../../../.github/workflows/ci.yml) `verify-linux` 门禁实测构建双架构三格式并校验 `dpkg-deb`、`.PKGINFO`、`--appimage-extract` 与 `SHA256SUMS.txt`；[release.yml](../../../../../../../.github/workflows/release.yml) 同步上传全部 6 个 Linux 产物并生成八行统一 `SHA256SUMS.txt`；
  - 新增 [ADR-003](../../../../../decisions/ADR-003-linux-package-formats.md) 记录轻量 AppImage、Arch 原生包及暂缓自动推送 AUR 的选型取舍。

## 实际验证

- `task verify` 全绿通过：Wails 绑定重新生成、`gofmt`、Prettier、ESLint（0 errors）、TypeScript、Vite 构建、175 个 Node 单测（含新增 `updaterPlatformKeys.test.ts`）、37 组 76 个 Vitest 单测、`go vet ./...` 与全量 Go 包单测全部通过。
- Linux 双架构三格式实包构建与解包核验通过：执行 `package-linux.sh --version v0.0.2-alpha.1 --arch all --format all` 成功产出 `amd64`（DEB `11.01 MB` / Arch `10.74 MB` / AppImage `10.65 MB`）与 `arm64`（DEB `10.20 MB` / Arch `9.94 MB` / AppImage `9.83 MB`）共 6 个包及 `SHA256SUMS.txt`；经 WSL Ubuntu `sha256sum -c`、`dpkg-deb --info`、Zstd Tar `.PKGINFO` 检查（`arch = x86_64/aarch64`、`pkgver = 0.0.2alpha1-1`、`depend = gtk3 / webkit2gtk-4.1`）以及 AppImage ELF Type 2 `AI\x02` 魔数与 `--appimage-extract` 解包核验全部合规。
- 跨平台交叉编译与门禁校验通过：`linux/amd64`、`linux/arm64`、`darwin/arm64`、`darwin/amd64` 的 `go vet` 与更新器测试包交叉编译全部退出 `0`；Shell 脚本 `bash -n` / `sh -n` 语法检查通过；全部改动手写源码与脚本均严格 `<= 200` 行；全部新增/修改 Markdown 相对链接存在性核验通过。
- **未验证事项**：尚未在真实 Arch Linux 桌面环境执行 `sudo pacman -U` 安装及图形会话直接双击运行 `.AppImage` 窗口渲染联调。

关联：[ADR-003](../../../../../decisions/ADR-003-linux-package-formats.md) · [产品范围](../../../../../product/PRD.md) · [架构概览](../../../../../architecture/OVERVIEW.md) · [构建与发版](../../../../../development/BUILD.md)
