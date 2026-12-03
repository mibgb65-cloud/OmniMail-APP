import type { TranslationKey } from "../i18n";
import { detectClientPlatform } from "./platform";

export interface UpdaterPlatformCopy {
  isMac: boolean;
  isLinux: boolean;
  supportsSilentInstall: boolean;
  readyBtnKey: TranslationKey;
  readyStageKey: TranslationKey;
  popSilentHintKey: TranslationKey | null;
  chipReadyWideKey: TranslationKey;
  chipReadyLaptopKey: TranslationKey;
  chipTooltipReadyKey: TranslationKey;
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
    isLinux: false,
    supportsSilentInstall: true,
    readyBtnKey: "updater.popSilentRestartBtn",
    readyStageKey: "updater.popReadyStage",
    popSilentHintKey: null,
    chipReadyWideKey: "updater.chipReadyWide",
    chipReadyLaptopKey: "updater.chipReadyLaptop",
    chipTooltipReadyKey: "updater.chipTooltipReady",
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
): string {
  const platform = detectClientPlatform(buildPlatform);
  if (platform === "darwin") {
    return `OmniMail-macos-universal-${fallbackVer}.dmg`;
  }
  if (platform === "linux") {
    const arch =
      (buildArch ?? "").trim().toLowerCase() === "arm64" ? "arm64" : "amd64";
    return `OmniMail-linux-${arch}-${fallbackVer}.deb`;
  }
  return `OmniMail-windows-Setup-${fallbackVer}.exe`;
}
