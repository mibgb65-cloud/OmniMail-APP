export const updaterLinux = {
  linuxOpenDebBtn: "打开 DEB 安装包",
  linuxReadyStage: "SHA-256 校验通过，点击打开 DEB 或通过 apt 安装完成升级",
  linuxPopSilentHint:
    "点击下载并完成 SHA-256 校验后，可调用系统软件包安装器或 sudo apt install 覆盖升级，保留全部本地空间",
  linuxChipReadyWide: "已校验 · 打开 DEB",
  linuxChipReadyLaptop: "安装 DEB",
  linuxChipTooltipReady:
    "新版本 {version} 已通过 SHA-256 校验 · 点击打开 DEB 软件包",
  linuxToastReadyTitle: "新版本 {version} DEB 已校验就绪",
  linuxToastReadyDetail:
    "点击顶栏或关于页「打开 DEB 安装包」，或打开目录执行 sudo apt install ./OmniMail-*.deb 完成升级",
  linuxAboutStatusReady: "DEB 已就绪",
  linuxAboutCardBannerReady:
    "新版本 {version} 已通过 SHA-256 强校验，点击打开 DEB 软件包完成覆盖升级",
  linuxAboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载架构对应的 DEB 安装包，强制比对 SHA256SUMS.txt；升级时 100% 保留本地空间与钥匙串凭据",
  linuxUpgradeStepsTitle: "Linux（Debian / Ubuntu）覆盖升级说明",
  linuxUpgradeStep1:
    "点击下方「打开 DEB 安装包」交给系统软件中心安装，或点击「打开安装包目录」；",
  linuxUpgradeStep2:
    "也可在安装包目录终端执行 sudo apt install ./OmniMail-linux-*.deb 完成覆盖安装；",
  linuxUpgradeStep3:
    "重启 OmniMail 即可，位于 ~/.local/share/OmniMail 或 ~/.cache/OmniMail 的本地数据与钥匙串凭据将无损保留。",

  linuxArchOpenBtn: "打开安装包目录",
  linuxArchReadyStage:
    "SHA-256 校验通过，点击定位安装包并通过 pacman -U 完成升级",
  linuxArchPopSilentHint:
    "点击下载并完成 SHA-256 校验后，将定位 .pkg.tar.zst 软件包，通过 sudo pacman -U 覆盖升级并保留本地空间",
  linuxArchChipReadyWide: "已校验 · 安装 Arch 包",
  linuxArchChipReadyLaptop: "安装 Arch 包",
  linuxArchChipTooltipReady:
    "新版本 {version} 已通过 SHA-256 校验 · 点击打开 Arch 软件包目录",
  linuxArchToastReadyTitle: "新版本 {version} Arch 软件包已校验就绪",
  linuxArchToastReadyDetail:
    "点击定位下载目录后执行 sudo pacman -U ./OmniMail-linux-*.pkg.tar.zst 完成升级",
  linuxArchAboutStatusReady: "Arch 包已就绪",
  linuxArchAboutCardBannerReady:
    "新版本 {version} 已通过 SHA-256 强校验，使用 pacman -U 安装即可完成覆盖升级",
  linuxArchAboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载架构对应的 Arch Linux (.pkg.tar.zst) 软件包，强制比对 SHA256SUMS.txt；升级无损保留本地空间与钥匙串凭据",
  linuxArchUpgradeStepsTitle: "Arch Linux 覆盖升级说明",
  linuxArchUpgradeStep1:
    "点击下方「打开安装包目录」定位已通过 SHA-256 校验的 .pkg.tar.zst 软件包；",
  linuxArchUpgradeStep2:
    "在该目录终端执行 sudo pacman -U ./OmniMail-linux-*.pkg.tar.zst 完成系统级覆盖升级；",
  linuxArchUpgradeStep3:
    "重新启动 OmniMail 即可，位于 ~/.local/share/OmniMail 的全部本地空间与钥匙串凭据将无损保留。",

  linuxAppImageOpenBtn: "定位新版本 AppImage",
  linuxAppImageReadyStage:
    "SHA-256 校验通过并已赋予可执行权限，替换原 AppImage 即可升级",
  linuxAppImagePopSilentHint:
    "点击下载并完成 SHA-256 校验后将自动赋予可执行权限，打开目录替换旧版 AppImage 即可保留全部本地空间",
  linuxAppImageChipReadyWide: "已校验 · 查看 AppImage",
  linuxAppImageChipReadyLaptop: "查看 AppImage",
  linuxAppImageChipTooltipReady:
    "新版本 {version} AppImage 已校验就绪 · 点击打开所在目录",
  linuxAppImageToastReadyTitle: "新版本 {version} AppImage 已校验就绪",
  linuxAppImageToastReadyDetail:
    "已自动赋予可执行权限，点击打开下载目录并用新文件替换原 AppImage 后重启即可",
  linuxAppImageAboutStatusReady: "AppImage 已就绪",
  linuxAppImageAboutCardBannerReady:
    "新版本 {version} AppImage 已通过 SHA-256 强校验并赋权，打开目录替换旧文件即可完成升级",
  linuxAppImageAboutSecurityDesc:
    "仅从受信任 HTTPS 源流式下载架构对应的通用 AppImage，强制比对 SHA256SUMS.txt 并自动赋予可执行权限，升级无损保留本地空间与钥匙串凭据",
  linuxAppImageUpgradeStepsTitle: "Linux AppImage 升级说明",
  linuxAppImageUpgradeStep1:
    "点击下方「定位新版本 AppImage」打开受控下载目录（文件已自动设置 chmod +x 可执行权限）；",
  linuxAppImageUpgradeStep2:
    "退出当前 OmniMail，将下载好的新 .AppImage 移动至你的常用应用目录替换旧版本；",
  linuxAppImageUpgradeStep3:
    "直接运行新版 AppImage 即可，位于 ~/.local/share/OmniMail 的全部本地空间与钥匙串凭据将无损保留。",
};
