import type { updater as zhUpdater } from "../zh/updater.ts";
import { updaterLinux } from "./updaterLinux.ts";

export const updater = {
  chipNewVersion: "New {version}",
  chipUpdateBadge: "Update",
  chipLaptopHasUpdate: "Update",
  chipDownloadingWide: "Downloading {percent}%{speedPart}",
  chipDownloadingSpeedPart: " · {speed}",
  chipVerifyingWide: "Verifying update…",
  chipReadyWide: "Restart to update",
  chipReadyLaptop: "Restart to update",
  chipInstallingWide: "Updating and restarting…",
  chipInstallingLaptop: "Updating…",
  chipErrorWide: "Update failed",
  chipErrorLaptop: "Retry",
  chipTooltipAvailable: "See what’s new in {version}",
  chipTooltipDownloading: "Downloading {version} ({percent}%)",
  chipTooltipVerifying: "Checking the downloaded file…",
  chipTooltipReady: "Restart OmniMail to update to {version}",
  chipTooltipError: "Update failed: {error}",

  popHeading: "Update Available",
  popCurrentLabel: "Current",
  popSizeLabel: "Package Size",
  popHighlightsTitle: "What’s new",
  popSilentHint:
    "OmniMail will restart automatically to install the update after download.",
  popComposeHoldHint:
    "You’re writing a message. OmniMail will wait for your confirmation before restarting.",
  popSkipBtn: "Skip version",
  popFullNotesBtn: "Release notes",
  popSilentUpdateBtn: "Download update",
  popCancelDownloadBtn: "Cancel download",
  popSilentRestartBtn: "Restart now",
  popRetryDownloadBtn: "Retry Download",
  popOpenFolderBtn: "Open folder",
  popDownloadingStage: "Downloading installer in background… {percent}%",
  popVerifyingStage: "Verifying the installer…",
  popReadyStage: "Update ready. Restart to install.",
  popInstallingStage: "Installing the update. OmniMail will restart shortly…",

  toastReadyAutoRestartTitle:
    "OmniMail will restart in 3 seconds to install {version}",
  toastReadyAutoRestartAction: "Restart later",
  toastReadyDraftSafeTitle: "{version} downloaded",
  toastReadyDraftSafeDetail:
    "When you finish writing, select Restart to update in the top bar.",
  toastSkippedTitle: "Muted automatic reminders for {version}",
  toastUpToDateTitle: "You're up to date ({version})",
  toastCheckFailedTitle: "Update check failed",

  aboutFooterHasUpdate: "New",
  aboutStatusLatest: "Up to date",
  aboutStatusHasUpdate: "Update {version}",
  aboutStatusDownloading: "Downloading {percent}%",
  aboutStatusReady: "Ready to restart",
  aboutCheckNowBtn: "Check for updates",
  aboutCheckingBtn: "Checking…",
  aboutLastCheckedLabel: "Last checked: {time}",
  aboutNeverCheckedLabel: "Not checked yet",
  aboutCardBannerAvailable: "Version {version} is available",
  aboutCardBannerDownloading:
    "Downloading {version} in background ({percent}%{speedPart})",
  aboutCardBannerVerifying: "Verifying the installer…",
  aboutCardBannerReady: "Restart OmniMail to install {version}.",
  aboutCardBannerError: "Update error: {error}",
  aboutViewChangelogBtn: "Release notes",

  aboutPrefsCardTitle: "Update settings",
  aboutAutoCheckTitle: "Check for updates automatically",
  aboutAutoCheckDesc:
    "Check 10 seconds after startup and every 12 hours after that.",
  aboutChannelTitle: "Update channel",
  aboutChannelDesc:
    "Beta releases offer early access to features and may be less stable.",
  aboutChannelStable: "Stable only",
  aboutChannelBeta: "Include Beta builds",
  aboutSecurityTitle: "Installer verification",
  aboutSecurityDesc:
    "OmniMail verifies the download before installation and keeps your local data and startup settings.",
  aboutSecurityBadge: "SHA-256",

  aboutLinksCardTitle: "Help and support",
  aboutOfficialWebsiteBtn: "Official Website",
  aboutGithubReleasesBtn: "GitHub Releases",
  aboutTermsCleanBtn: "Terms of Service",
  aboutPrivacyCleanBtn: "Privacy Policy",

  modalFullNotesTitle: "Release notes",
  modalShaVerifiedLabel: "SHA-256 verified: {hash}",
  modalManualInstallBtn: "Install manually",
  modalOpenDownloadDirBtn: "Open Download Folder",
  modalErrorRetryBtn: "Retry Check",

  macOpenDmgBtn: "Open DMG",
  macRevealInFinderBtn: "Show in Finder",
  macReadyStage: "Open the DMG and drag OmniMail to Applications.",
  macPopSilentHint:
    "After download, open the DMG and drag OmniMail to Applications.",
  macChipReadyWide: "Open DMG",
  macChipReadyLaptop: "Open DMG",
  macChipTooltipReady: "Open the DMG for {version}",
  macToastReadyTitle: "{version} downloaded",
  macToastReadyDetail: "Open the DMG and drag OmniMail to Applications.",
  macAboutStatusReady: "DMG Ready",
  macAboutCardBannerReady: "Open the downloaded DMG to install {version}.",
  macAboutSecurityDesc:
    "OmniMail verifies the DMG before opening it. Updates keep your workspaces and Keychain sign-in details.",
  macUpgradeStepsTitle: "Update on macOS",
  macUpgradeStep1: "Open the downloaded DMG.",
  macUpgradeStep2:
    "Quit OmniMail with ⌘Q. Drag OmniMail.app to Applications and choose Replace.",
  macUpgradeStep3: "Reopen OmniMail.",

  ...updaterLinux,
} satisfies typeof zhUpdater;
