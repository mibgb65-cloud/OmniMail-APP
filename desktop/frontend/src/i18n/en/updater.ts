import type { updater as zhUpdater } from "../zh/updater.ts";

export const updater = {
  chipNewVersion: "New {version}",
  chipUpdateBadge: "Update",
  chipLaptopHasUpdate: "Update",
  chipDownloadingWide: "Downloading {percent}%{speedPart}",
  chipDownloadingSpeedPart: " · {speed}",
  chipVerifyingWide: "Verifying SHA-256…",
  chipReadyWide: "Verified · Click to restart",
  chipReadyLaptop: "Restart to update",
  chipInstallingWide: "Updating & restarting…",
  chipInstallingLaptop: "Updating…",
  chipErrorWide: "Update error · Retry",
  chipErrorLaptop: "Retry",
  chipTooltipAvailable: "New version {version} available · Click to update",
  chipTooltipDownloading:
    "Downloading {version} ({percent}%) · Click for details",
  chipTooltipVerifying: "Verifying SHA-256 package integrity…",
  chipTooltipReady:
    "{version} passed SHA-256 check · Click to silently restart",
  chipTooltipError: "Update failed: {error}",

  popHeading: "Update Available",
  popCurrentLabel: "Current",
  popSizeLabel: "Package Size",
  popVerifyLabel: "Integrity",
  popVerifyValue: "SHA-256 Verified",
  popHighlightsTitle: "What's New",
  popHighlightsFallback:
    "Includes experience improvements, protocol reliability, and security fixes",
  popSilentHint:
    "Downloads and verifies in the background, then upgrades silently and restarts automatically without wizard prompts",
  popComposeHoldHint:
    "Open compose draft detected — OmniMail will wait for your confirmation before restarting",
  popSkipBtn: "Skip version",
  popFullNotesBtn: "Full notes",
  popSilentUpdateBtn: "One-Click Silent Update",
  popCancelDownloadBtn: "Cancel download",
  popSilentRestartBtn: "Silent Restart Now",
  popRetryDownloadBtn: "Retry Download",
  popOpenFolderBtn: "Open folder",
  popDownloadingStage: "Downloading installer in background… {percent}%",
  popVerifyingStage: "Matching SHA256SUMS.txt digest…",
  popReadyStage: "SHA-256 verified — ready to silently upgrade and restart",
  popInstallingStage: "Launching silent installer and closing cleanly…",

  toastReadyAutoRestartTitle:
    "{version} verified — restarting silently in 3s to finish update",
  toastReadyAutoRestartAction: "Later",
  toastReadyDraftSafeTitle: "{version} downloaded and SHA-256 verified",
  toastReadyDraftSafeDetail:
    "Compose draft is open — click “Verified · Click to restart” in the top bar whenever ready",
  toastSkippedTitle: "Muted automatic reminders for {version}",
  toastUpToDateTitle: "You're up to date ({version})",
  toastCheckFailedTitle: "Update check failed",

  aboutHeaderSub:
    "Inspect current build, release channel, and automatic update preferences",
  aboutFooterHasUpdate: "New",
  aboutStatusLatest: "Up to date",
  aboutStatusHasUpdate: "Update {version}",
  aboutStatusDownloading: "Downloading {percent}%",
  aboutStatusReady: "Ready to restart",
  aboutCheckNowBtn: "Check for updates",
  aboutCheckingBtn: "Checking…",
  aboutLastCheckedLabel: "Last checked: {time}",
  aboutNeverCheckedLabel: "Not checked yet",
  aboutCardBannerAvailable:
    "New release {version} is available for background verification and silent upgrade",
  aboutCardBannerDownloading:
    "Downloading {version} in background ({percent}%{speedPart})",
  aboutCardBannerVerifying: "Verifying SHA-256 cryptographic digest…",
  aboutCardBannerReady:
    "{version} passed strict SHA-256 check — click to upgrade and restart silently",
  aboutCardBannerError: "Update error: {error}",
  aboutViewChangelogBtn: "Release notes",

  aboutPrefsCardTitle: "Automatic Updates & Release Channel",
  aboutAutoCheckTitle: "Check for updates automatically on launch",
  aboutAutoCheckDesc:
    "Checks quietly 10s after launch and every 12 hours without interrupting your workflow",
  aboutChannelTitle: "Update channel preference (GitHub Releases feed)",
  aboutChannelDesc:
    "Independent of the installed build track above; prerelease builds include Beta by default for smooth upgrades",
  aboutChannelStable: "Stable only",
  aboutChannelBeta: "Include Beta builds",
  aboutSecurityTitle: "Cryptographic verification & silent upgrade",
  aboutSecurityDesc:
    "Streams over trusted HTTPS, verifies SHA256SUMS.txt, and runs NSIS silent upgrade while preserving workspaces and startup settings",
  aboutSecurityBadge: "SHA-256 Enforced",

  aboutLinksCardTitle: "Legal, Open Source & Diagnostics",
  aboutOfficialWebsiteBtn: "Official Website",
  aboutGithubReleasesBtn: "GitHub Releases",
  aboutTermsCleanBtn: "Terms of Service",
  aboutPrivacyCleanBtn: "Privacy Policy",

  modalFullNotesTitle: "Release Notes",
  modalShaVerifiedLabel: "SHA-256 verified: {hash}",
  modalManualInstallBtn: "Interactive Wizard",
  modalOpenDownloadDirBtn: "Open Download Folder",
  modalErrorRetryBtn: "Retry Check",

  macOpenDmgBtn: "Open DMG Installer",
  macRevealInFinderBtn: "Show in Finder",
  macReadyStage:
    "SHA-256 verified — open DMG and drag to Applications to upgrade",
  macPopSilentHint:
    "Downloads and verifies SHA-256 in the background, then mounts the DMG so you can drag OmniMail.app to Applications",
  macChipReadyWide: "Verified · Open DMG",
  macChipReadyLaptop: "Open DMG",
  macChipTooltipReady:
    "{version} passed SHA-256 check · Click to open DMG installer",
  macToastReadyTitle: "{version} Universal DMG verified",
  macToastReadyDetail:
    "Click “Open DMG Installer” in the top bar or About settings and drag to Applications",
  macAboutStatusReady: "DMG Ready",
  macAboutCardBannerReady:
    "{version} passed strict SHA-256 check — open DMG and drag to Applications to upgrade",
  macAboutSecurityDesc:
    "Streams Universal DMG over trusted HTTPS and verifies SHA256SUMS.txt; upgrading preserves all local workspaces and Keychain credentials",
  macUpgradeStepsTitle: "3-Step macOS Upgrade Guide",
  macUpgradeStep1:
    "Click “Open DMG Installer” below to mount the verified disk image;",
  macUpgradeStep2:
    "Quit OmniMail (⌘Q), then drag OmniMail.app into Applications and choose “Replace”;",
  macUpgradeStep3:
    "Relaunch OmniMail — all local workspaces and caches under ~/Library/Application Support/OmniMail remain intact.",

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
  linuxUpgradeStepsTitle: "Linux Upgrade Guide",
  linuxUpgradeStep1:
    "Click “Open DEB Package” below to launch your desktop software installer, or open the download folder;",
  linuxUpgradeStep2:
    "Alternatively run sudo apt install ./OmniMail-linux-*.deb in a terminal to install over the previous version;",
  linuxUpgradeStep3:
    "Relaunch OmniMail — all local workspaces and keyring secrets remain completely intact.",
} satisfies typeof zhUpdater;
