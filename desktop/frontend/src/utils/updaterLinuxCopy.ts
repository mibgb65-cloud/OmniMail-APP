import type { UpdaterPlatformCopy } from "./updaterPlatformKeys.ts";

export type LinuxPackageKind = "deb" | "archlinux" | "appimage";

export function resolveLinuxPackageKind(
  packageType?: string,
  assetOrFilePath?: string,
): LinuxPackageKind {
  const assetLow = (assetOrFilePath ?? "").trim().toLowerCase();
  if (assetLow.endsWith(".pkg.tar.zst")) return "archlinux";
  if (assetLow.endsWith(".deb")) return "deb";
  if (assetLow.endsWith(".appimage")) return "appimage";

  const pkgLow = (packageType ?? "").trim().toLowerCase();
  if (pkgLow === "arch" || pkgLow === "archlinux") return "archlinux";
  if (pkgLow === "deb") return "deb";
  if (pkgLow === "appimage") return "appimage";
  return "appimage";
}

export function buildLinuxUpdaterCopy(
  kind: LinuxPackageKind,
): UpdaterPlatformCopy {
  if (kind === "archlinux") {
    return {
      isMac: false,
      isLinux: true,
      supportsSilentInstall: false,
      hideSecondaryFolderBtn: true,
      readyBtnKey: "updater.linuxArchOpenBtn",
      readyStageKey: "updater.linuxArchReadyStage",
      popSilentHintKey: "updater.linuxArchPopSilentHint",
      chipReadyWideKey: "updater.linuxArchChipReadyWide",
      chipReadyLaptopKey: "updater.linuxArchChipReadyLaptop",
      chipTooltipReadyKey: "updater.linuxArchChipTooltipReady",
      toastReadyTitleKey: "updater.linuxArchToastReadyTitle",
      toastReadyDetailKey: "updater.linuxArchToastReadyDetail",
      aboutStatusReadyKey: "updater.linuxArchAboutStatusReady",
      aboutCardBannerReadyKey: "updater.linuxArchAboutCardBannerReady",
      aboutSecurityDescKey: "updater.linuxArchAboutSecurityDesc",
      openDownloadDirBtnKey: "updater.modalOpenDownloadDirBtn",
      upgradeSteps: {
        titleKey: "updater.linuxArchUpgradeStepsTitle",
        step1Key: "updater.linuxArchUpgradeStep1",
        step2Key: "updater.linuxArchUpgradeStep2",
        step3Key: "updater.linuxArchUpgradeStep3",
      },
    };
  }
  if (kind === "deb") {
    return {
      isMac: false,
      isLinux: true,
      supportsSilentInstall: false,
      readyBtnKey: "updater.linuxOpenDebBtn",
      readyStageKey: "updater.linuxReadyStage",
      popSilentHintKey: "updater.linuxPopSilentHint",
      chipReadyWideKey: "updater.linuxChipReadyWide",
      chipReadyLaptopKey: "updater.linuxChipReadyLaptop",
      chipTooltipReadyKey: "updater.linuxChipTooltipReady",
      toastReadyTitleKey: "updater.linuxToastReadyTitle",
      toastReadyDetailKey: "updater.linuxToastReadyDetail",
      aboutStatusReadyKey: "updater.linuxAboutStatusReady",
      aboutCardBannerReadyKey: "updater.linuxAboutCardBannerReady",
      aboutSecurityDescKey: "updater.linuxAboutSecurityDesc",
      openDownloadDirBtnKey: "updater.modalOpenDownloadDirBtn",
      upgradeSteps: {
        titleKey: "updater.linuxUpgradeStepsTitle",
        step1Key: "updater.linuxUpgradeStep1",
        step2Key: "updater.linuxUpgradeStep2",
        step3Key: "updater.linuxUpgradeStep3",
      },
    };
  }
  return {
    isMac: false,
    isLinux: true,
    supportsSilentInstall: false,
    hideSecondaryFolderBtn: true,
    readyBtnKey: "updater.linuxAppImageOpenBtn",
    readyStageKey: "updater.linuxAppImageReadyStage",
    popSilentHintKey: "updater.linuxAppImagePopSilentHint",
    chipReadyWideKey: "updater.linuxAppImageChipReadyWide",
    chipReadyLaptopKey: "updater.linuxAppImageChipReadyLaptop",
    chipTooltipReadyKey: "updater.linuxAppImageChipTooltipReady",
    toastReadyTitleKey: "updater.linuxAppImageToastReadyTitle",
    toastReadyDetailKey: "updater.linuxAppImageToastReadyDetail",
    aboutStatusReadyKey: "updater.linuxAppImageAboutStatusReady",
    aboutCardBannerReadyKey: "updater.linuxAppImageAboutCardBannerReady",
    aboutSecurityDescKey: "updater.linuxAppImageAboutSecurityDesc",
    openDownloadDirBtnKey: "updater.modalOpenDownloadDirBtn",
    upgradeSteps: {
      titleKey: "updater.linuxAppImageUpgradeStepsTitle",
      step1Key: "updater.linuxAppImageUpgradeStep1",
      step2Key: "updater.linuxAppImageUpgradeStep2",
      step3Key: "updater.linuxAppImageUpgradeStep3",
    },
  };
}
