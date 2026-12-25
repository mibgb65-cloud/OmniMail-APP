import {
  isSyncLabelActive,
  localizeBuiltinText,
  translateWithLang,
} from "../i18n/index.ts";
import type { EmailAccount } from "../types/account.ts";
import type { LanguageCode } from "../types/settings.ts";
import type { RuntimeBannerMode } from "../types/ui.ts";
import {
  deriveAccountSyncState,
  type SyncChipTone,
} from "./accountSyncState.ts";
import type { ViewportMode } from "./useViewportMode.ts";

export interface SyncChipModel {
  tone: SyncChipTone;
  text: string;
  showChevron: boolean;
  opensPopover: boolean;
  compactIconOnly?: boolean;
}

export function buildSyncChipModel(params: {
  accounts: readonly EmailAccount[];
  accountsHydrated?: boolean;
  bannerMode: RuntimeBannerMode;
  syncLabel: string;
  viewport: ViewportMode;
  showJustDone: boolean;
  lang: LanguageCode;
  manualSyncPending?: boolean;
}): SyncChipModel {
  const {
    accounts,
    accountsHydrated = true,
    bannerMode,
    syncLabel,
    viewport,
    showJustDone,
    lang,
    manualSyncPending,
  } = params;
  const isCompact = viewport === "compact";
  const isLaptop = viewport === "laptop";

  if (accounts.length === 0) {
    if (!accountsHydrated) {
      return {
        tone: "syncing",
        text: isCompact
          ? translateWithLang(lang, "topbar.syncingShort")
          : translateWithLang(lang, "topbar.syncingEllipsis"),
        showChevron: false,
        opensPopover: false,
      };
    }
    return {
      tone: "empty",
      text: translateWithLang(lang, "topbar.noAccount"),
      showChevron: false,
      opensPopover: false,
    };
  }

  const derived = deriveAccountSyncState(accounts);
  const activelySyncing =
    Boolean(manualSyncPending) || derived.syncingAccounts.length > 0;

  if (activelySyncing) {
    const fallback = translateWithLang(lang, "topbar.syncingEllipsis");
    return {
      tone: "syncing",
      text: isCompact
        ? translateWithLang(lang, "topbar.syncingShort")
        : isSyncLabelActive(syncLabel)
          ? localizeBuiltinText(syncLabel, lang)
          : fallback,
      showChevron: true,
      opensPopover: true,
    };
  }

  if (bannerMode === "offline") {
    return {
      tone: "offline",
      text: isCompact
        ? translateWithLang(lang, "topbar.offlineShort")
        : translateWithLang(lang, "topbar.offlineCached"),
      showChevron: false,
      opensPopover: false,
    };
  }

  if (derived.authExpiredAccounts.length > 0) {
    const count = derived.authExpiredAccounts.length;
    return {
      tone: "danger",
      text:
        isCompact || isLaptop
          ? translateWithLang(lang, "topbar.chipAuthShort", { count })
          : translateWithLang(lang, "topbar.chipAuthExpiredCount", { count }),
      showChevron: true,
      opensPopover: true,
    };
  }

  if (derived.errorAccounts.length > 0) {
    const count = derived.errorAccounts.length;
    return {
      tone: "warning",
      text: isCompact
        ? translateWithLang(lang, "topbar.chipBlockedShort", { count })
        : translateWithLang(lang, "topbar.chipBlockedCount", { count }),
      showChevron: true,
      opensPopover: true,
    };
  }

  if (showJustDone) {
    return {
      tone: "done",
      text:
        isCompact || isLaptop
          ? translateWithLang(lang, "topbar.syncedShort")
          : translateWithLang(lang, "topbar.allSyncedDone"),
      showChevron: false,
      opensPopover: false,
    };
  }

  return {
    tone: "healthy",
    text: isCompact
      ? translateWithLang(lang, "topbar.syncedShort")
      : isLaptop
        ? translateWithLang(lang, "topbar.accountsSyncedCount", {
            count: accounts.length,
          })
        : translateWithLang(lang, "topbar.allAccountsSynced"),
    showChevron: false,
    opensPopover: false,
    compactIconOnly: true,
  };
}
