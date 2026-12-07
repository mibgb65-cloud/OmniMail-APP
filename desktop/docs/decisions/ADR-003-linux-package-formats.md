# ADR-003：Linux 多格式分发选型（DEB、Arch Linux 与轻量 AppImage）

状态：已采纳（2026-12-04）

## 背景与备选

早期 Linux 桌面端仅分发双架构 `.deb` 软件包，在 Arch Linux、Fedora、openSUSE、NixOS 等非 Debian 系发行版上缺乏开箱即用的官方安装包（[Issue #69](https://github.com/mibgb65-cloud/OmniMail-APP/issues/69)）。备选方案包括：

1. **使用 `linuxdeploy` 将 `gtk3`、`webkit2gtk` 与宿主机图形库全量捆绑进重型 AppImage**：单包体积膨胀至 100 MB+，跨架构构建需额外 ARM64 原生 Runner，且将 Ubuntu 编译环境的 glibc / Mesa / EGL 库打入镜像后，在滚动更新的 Arch Linux 与 Fedora Wayland 会话下极易与宿主机显卡驱动冲突导致 WebKit 白屏或崩溃。
2. **立即在 CI 自动向 AUR 推送 PKGBUILD**：高频 Beta 迭代阶段需要额外托管外部 AUR SSH 私钥并维护双包（`omnimail-bin` / `omnimail-beta-bin`），发版链路耦合外部社区仓库可用性。
3. **复用纯 Go 零 CGO 二进制产出标准 `.deb` + Arch `.pkg.tar.zst` + 轻量宿主机 WebKit `.AppImage`**：保持 `purego` 运行期动态加载宿主机系统库的架构优势，单台 `ubuntu-latest` Runner 一次交叉编译即可合成 `amd64` 与 `arm64` 三种格式共 6 个包。

## 决定

1. **三格式双架构同步分发**：每次发版统一构建 `OmniMail-linux-{amd64,arm64}-<pkgVer>.{deb,pkg.tar.zst,AppImage}`，全部纳入统一 `SHA256SUMS.txt` 强校验。
2. **Arch Linux 原生包**：复用 `wails3 tool package -format archlinux`（nFPM），声明 Arch 官方依赖名（`gtk3`、`webkit2gtk-4.1`），并将预发布版本映射为符合 `pacman` / `vercmp` 规范的无连字符 `pkgver`（如 `0.0.2beta5-1`）；AUR 仓库留待正式版阶段按需上架。
3. **轻量 Type 2 AppImage**：AppDir 仅封装纯 Go 主程序、`.desktop`、Hicolor 图标与带共享库预检提示的 `AppRun`，不捆绑宿主机 `gtk3` / `webkit2gtk`；使用固定版本且锁定 SHA-256 摘要的官方静态 `type2-runtime`（`x86_64` / `aarch64`）拼合 `mksquashfs`（`zstd` 压缩）直接产出标准 Type 2 `.AppImage`，无需构建机开启 FUSE。
4. **更新器多形态闭环**：客户端在 Linux 下自动识别 `$APPIMAGE`、`pacman` / `/etc/os-release`（Arch 系）与 `dpkg`（Debian 系），未知发行版或便携运行默认回退匹配 `.AppImage`；首阶段对 `.AppImage` 采用稳健的「SHA-256 校验 + 自动 `chmod 0755` + 打开目录替换引导」，暂不引入跨挂载点与外部集成器冲突的原地自覆盖。

## 影响

Linux 构建耗时仅增加数秒，单包体积维持在 ~10 MB 量级，覆盖 Debian/Ubuntu、Arch/Manjaro/CachyOS 及 Fedora/openSUSE 等主流发行版；应用内更新器与前端升级引导按实际安装形态精准匹配资产后缀，消除非 Debian 用户误下载 `.deb` 的割裂体验。
