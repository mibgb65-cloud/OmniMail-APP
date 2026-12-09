import type { TranslationKey } from "../i18n";
import { detectClientPlatform } from "./platform.ts";
import {
  buildLinuxUpdaterCopy,
  resolveLinuxPackageKind,
  type LinuxPackageKind,
} from "./updaterLinuxCopy.ts";

export { resolveLinuxPackageKind, type LinuxPackageKind };

export interface UpdaterPlatformCopy {
  isMac: boolean;
  isLinux: boolean;
  supportsSilentInstall: boolean;
  hideSecondaryFolderBtn?: boolean;
  readyBtnKey: TranslationKey;
  readyStageKey: TranslationKey;
  popSilentHintKey: TranslationKey | null;
  chipReadyWideKey: TranslationKey;
  chipReadyLaptopKey: TranslationKey;
  chipTooltipReadyKey: TranslationKey;
  toastReadyTitleKey: TranslationKey | null;
  toastReadyDetailKey: TranslationKey | null;
  aboutStatusReadyKey: TranslationKey;
  aboutCardBannerReadyKey: TranslationKey;
  aboutSecurityDescKey: TranslationKey;
  openDownloadDirBtnKey: TranslationKey;
  upgradeSteps: {
    titleKey: TranslationKey;
    step1Key: TranslationKey;
    step2Key: TranslationKey;
    step3Key: TranslationKey;
  } | null;
}

export function resolveUpdaterPlatformCopy(
  buildPlatform?: string,
  packageType?: string,
  assetOrFilePath?: string,
): UpdaterPlatformCopy {
  const platform = detectClientPlatform(buildPlatform);
  if (platform === "darwin") {
    return {
      isMac: true,
      isLinux: false,
      supportsSilentInstall: false,
      readyBtnKey: "updater.macOpenDmgBtn",
      readyStageKey: "updater.macReadyStage",
      popSilentHintKey: "updater.macPopSilentHint",
      chipReadyWideKey: "updater.macChipReadyWide",
      chipReadyLaptopKey: "updater.macChipReadyLaptop",
      chipTooltipReadyKey: "updater.macChipTooltipReady",
      toastReadyTitleKey: "updater.macToastReadyTitle",
      toastReadyDetailKey: "updater.macToastReadyDetail",
      aboutStatusReadyKey: "updater.macAboutStatusReady",
      aboutCardBannerReadyKey: "updater.macAboutCardBannerReady",
      aboutSecurityDescKey: "updater.macAboutSecurityDesc",
      openDownloadDirBtnKey: "updater.macRevealInFinderBtn",
      upgradeSteps: {
        titleKey: "updater.macUpgradeStepsTitle",
        step1Key: "updater.macUpgradeStep1",
        step2Key: "updater.macUpgradeStep2",
        step3Key: "updater.macUpgradeStep3",
      },
    };
  }
  if (platform === "linux") {
    return buildLinuxUpdaterCopy(
      resolveLinuxPackageKind(packageType, assetOrFilePath),
    );
  }
  return {
    isMac: false,
    isLinux: false,
    supportsSilentInstall: true,
    readyBtnKey: "updater.popSilentRestartBtn",
    readyStageKey: "updater.popReadyStage",
    popSilentHintKey: null,
    chipReadyWideKey: "updater.chipReadyWide",
    chipReadyLaptopKey: "updater.chipReadyLaptop",
    chipTooltipReadyKey: "updater.chipTooltipReady",
    toastReadyTitleKey: null,
    toastReadyDetailKey: null,
    aboutStatusReadyKey: "updater.aboutStatusReady",
    aboutCardBannerReadyKey: "updater.aboutCardBannerReady",
    aboutSecurityDescKey: "updater.aboutSecurityDesc",
    openDownloadDirBtnKey: "updater.modalOpenDownloadDirBtn",
    upgradeSteps: null,
  };
}

export function buildFallbackInstallerAssetName(
  fallbackVer: string,
  buildPlatform?: string,
  buildArch?: string,
  packageType?: string,
): string {
  const platform = detectClientPlatform(buildPlatform);
  if (platform === "darwin") {
    return `OmniMail-macos-universal-${fallbackVer}.dmg`;
  }
  if (platform === "linux") {
    const arch =
      (buildArch ?? "").trim().toLowerCase() === "arm64" ? "arm64" : "amd64";
    const kind = resolveLinuxPackageKind(packageType);
    const ext =
      kind === "archlinux"
        ? ".pkg.tar.zst"
        : kind === "deb"
          ? ".deb"
          : ".AppImage";
    return `OmniMail-linux-${arch}-${fallbackVer}${ext}`;
  }
  return `OmniMail-windows-Setup-${fallbackVer}.exe`;
}
