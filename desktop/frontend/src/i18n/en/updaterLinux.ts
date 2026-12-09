import type { updaterLinux as zhUpdaterLinux } from "../zh/updaterLinux.ts";

export const updaterLinux = {
  linuxOpenDebBtn: "Open DEB Package",
  linuxReadyStage:
    "SHA-256 verified — open DEB package or upgrade via apt to finish",
  linuxPopSilentHint:
    "Downloads and verifies SHA-256 in the background, then opens the DEB package in your software installer while preserving workspaces",
  linuxChipReadyWide: "Verified · Open DEB",
  linuxChipReadyLaptop: "Install DEB",
  linuxChipTooltipReady:
    "{version} passed SHA-256 check · Click to open DEB package",
  linuxToastReadyTitle: "{version} DEB package verified",
  linuxToastReadyDetail:
    "Click “Open DEB Package” in the top bar or About settings, or install via sudo apt install ./OmniMail-*.deb",
  linuxAboutStatusReady: "DEB Ready",
  linuxAboutCardBannerReady:
    "{version} passed strict SHA-256 check — open DEB package to finish upgrading",
  linuxAboutSecurityDesc:
    "Streams architecture-matched DEB packages over trusted HTTPS and verifies SHA256SUMS.txt; upgrading preserves all local workspaces and keyring secrets",
  linuxUpgradeStepsTitle: "Linux (Debian / Ubuntu) Upgrade Guide",
  linuxUpgradeStep1:
    "Click “Open DEB Package” below to launch your desktop software installer, or open the download folder;",
  linuxUpgradeStep2:
    "Alternatively run sudo apt install ./OmniMail-linux-*.deb in a terminal to install over the previous version;",
  linuxUpgradeStep3:
    "Relaunch OmniMail — all local workspaces and keyring secrets remain completely intact.",

  linuxArchOpenBtn: "Open Package Folder",
  linuxArchReadyStage:
    "SHA-256 verified — open folder and upgrade via pacman -U",
  linuxArchPopSilentHint:
    "Downloads and verifies SHA-256 in the background, then reveals the .pkg.tar.zst package for sudo pacman -U upgrade",
  linuxArchChipReadyWide: "Verified · Arch Package",
  linuxArchChipReadyLaptop: "Arch Pkg",
  linuxArchChipTooltipReady:
    "{version} passed SHA-256 check · Click to reveal Arch package",
  linuxArchToastReadyTitle: "{version} Arch package verified",
  linuxArchToastReadyDetail:
    "Open the download folder and run sudo pacman -U ./OmniMail-linux-*.pkg.tar.zst to upgrade",
  linuxArchAboutStatusReady: "Arch Pkg Ready",
  linuxArchAboutCardBannerReady:
    "{version} passed strict SHA-256 check — install with pacman -U to finish upgrading",
  linuxArchAboutSecurityDesc:
    "Streams architecture-matched Arch Linux (.pkg.tar.zst) packages over trusted HTTPS and verifies SHA256SUMS.txt while preserving local workspaces",
  linuxArchUpgradeStepsTitle: "Arch Linux Upgrade Guide",
  linuxArchUpgradeStep1:
    "Click “Open Package Folder” below to reveal the SHA-256 verified .pkg.tar.zst archive;",
  linuxArchUpgradeStep2:
    "Run sudo pacman -U ./OmniMail-linux-*.pkg.tar.zst in a terminal inside that folder;",
  linuxArchUpgradeStep3:
    "Relaunch OmniMail — all local workspaces and keyring secrets under ~/.local/share/OmniMail remain intact.",

  linuxAppImageOpenBtn: "Reveal New AppImage",
  linuxAppImageReadyStage:
    "SHA-256 verified and marked executable — replace your AppImage to upgrade",
  linuxAppImagePopSilentHint:
    "Downloads, verifies SHA-256, and marks the new AppImage executable so you can replace the previous file while keeping all workspaces",
  linuxAppImageChipReadyWide: "Verified · AppImage",
  linuxAppImageChipReadyLaptop: "AppImage",
  linuxAppImageChipTooltipReady:
    "{version} AppImage verified · Click to reveal download folder",
  linuxAppImageToastReadyTitle: "{version} AppImage verified",
  linuxAppImageToastReadyDetail:
    "Marked executable automatically — open the folder, replace your previous AppImage, and relaunch",
  linuxAppImageAboutStatusReady: "AppImage Ready",
  linuxAppImageAboutCardBannerReady:
    "{version} AppImage passed strict SHA-256 check and is executable — replace your old file to finish upgrading",
  linuxAppImageAboutSecurityDesc:
    "Streams architecture-matched AppImage bundles over trusted HTTPS, verifies SHA256SUMS.txt, and sets executable permissions automatically",
  linuxAppImageUpgradeStepsTitle: "Linux AppImage Upgrade Guide",
  linuxAppImageUpgradeStep1:
    "Click “Reveal New AppImage” below to open the verified download folder (chmod +x is applied automatically);",
  linuxAppImageUpgradeStep2:
    "Quit OmniMail and move the new .AppImage over your existing application file;",
  linuxAppImageUpgradeStep3:
    "Launch the updated AppImage — all local workspaces and keyring secrets under ~/.local/share/OmniMail remain intact.",
} satisfies typeof zhUpdaterLinux;
