import type { updaterLinux as zhUpdaterLinux } from "../zh/updaterLinux.ts";

export const updaterLinux = {
  linuxOpenDebBtn: "Open DEB Package",
  linuxReadyStage: "Open the DEB package to install the update.",
  linuxPopSilentHint:
    "After download, use the system installer or apt to install the update.",
  linuxChipReadyWide: "Open DEB",
  linuxChipReadyLaptop: "Open DEB",
  linuxChipTooltipReady: "Open the DEB package for {version}",
  linuxToastReadyTitle: "DEB package for {version} downloaded",
  linuxToastReadyDetail: "Open the package and follow the installation steps.",
  linuxAboutStatusReady: "DEB Ready",
  linuxAboutCardBannerReady: "Open the DEB package to install {version}.",
  linuxAboutSecurityDesc:
    "OmniMail checks the DEB file before installation. Updates keep your local data and sign-in details.",
  linuxUpgradeStepsTitle: "Update on Debian or Ubuntu",
  linuxUpgradeStep1: "Open the DEB package and follow the installation steps.",
  linuxUpgradeStep2:
    "Alternatively, run sudo apt install ./OmniMail-linux-*.deb in the download folder.",
  linuxUpgradeStep3: "Reopen OmniMail.",

  linuxArchOpenBtn: "Open Package Folder",
  linuxArchReadyStage:
    "Open the package folder and install the update with pacman.",
  linuxArchPopSilentHint: "After download, install the update with pacman.",
  linuxArchChipReadyWide: "Show package",
  linuxArchChipReadyLaptop: "Show package",
  linuxArchChipTooltipReady: "Open the package folder for {version}",
  linuxArchToastReadyTitle: "Package for {version} downloaded",
  linuxArchToastReadyDetail:
    "Use pacman to install the update from the download folder.",
  linuxArchAboutStatusReady: "Arch Pkg Ready",
  linuxArchAboutCardBannerReady:
    "Install the downloaded {version} package with pacman.",
  linuxArchAboutSecurityDesc:
    "OmniMail verifies the package before installation. Updates keep your local data.",
  linuxArchUpgradeStepsTitle: "Update on Arch Linux",
  linuxArchUpgradeStep1: "Open the package folder.",
  linuxArchUpgradeStep2:
    "Run sudo pacman -U ./OmniMail-linux-*.pkg.tar.zst in that folder.",
  linuxArchUpgradeStep3: "Reopen OmniMail.",

  linuxAppImageOpenBtn: "Show AppImage",
  linuxAppImageReadyStage:
    "Replace your current AppImage with the downloaded file.",
  linuxAppImagePopSilentHint:
    "After download, replace your current AppImage and reopen OmniMail.",
  linuxAppImageChipReadyWide: "Show AppImage",
  linuxAppImageChipReadyLaptop: "AppImage",
  linuxAppImageChipTooltipReady:
    "Show the AppImage for {version} in its folder",
  linuxAppImageToastReadyTitle: "AppImage for {version} downloaded",
  linuxAppImageToastReadyDetail:
    "Quit OmniMail, replace the old file and reopen the app.",
  linuxAppImageAboutStatusReady: "AppImage Ready",
  linuxAppImageAboutCardBannerReady:
    "Replace your current AppImage with the downloaded {version} file.",
  linuxAppImageAboutSecurityDesc:
    "OmniMail verifies the AppImage and makes it executable after download.",
  linuxAppImageUpgradeStepsTitle: "Update your AppImage",
  linuxAppImageUpgradeStep1: "Open the download folder.",
  linuxAppImageUpgradeStep2:
    "Quit OmniMail and replace your current AppImage with the downloaded file.",
  linuxAppImageUpgradeStep3: "Run the new AppImage.",
} satisfies typeof zhUpdaterLinux;
