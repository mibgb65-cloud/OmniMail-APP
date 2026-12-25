import { useCallback, useRef, useState } from "react";
import { INITIAL_SETTINGS } from "../data/settingsDefaults";
import { getCurrentLanguage, setCurrentLanguage, t } from "../i18n";
import {
  accountApi,
  contactApi,
  profileApi,
  ruleApi,
} from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type { AppSettings } from "../types/settings";
import type {
  OverlayModal,
  RuntimeBannerMode,
  WorkspaceScreen,
} from "../types/ui";
import {
  deriveAccountSyncState,
  reconcileRuntimeSyncState,
  resolveIdleSyncLabel,
} from "./accountSyncState";
import { readInitialThemeState } from "./themeTransition";
import { useManualSyncCounter } from "./useManualSyncCounter";
import { useWorkspaceCollections } from "./useWorkspaceCollections";
import { useWorkspaceThemeSettings } from "./useWorkspaceTheme";

export function useWorkspaceStore() {
  const collections = useWorkspaceCollections();
  const [screen, setScreen] = useState<WorkspaceScreen>("mail");
  const [settings, setSettings] = useState<AppSettings>(() => {
    const initial = { ...INITIAL_SETTINGS, ...readInitialThemeState() };
    setCurrentLanguage(initial.language);
    return initial;
  });
  const [overlay, setOverlay] = useState<OverlayModal>({ type: "none" });
  const [bannerMode, setBannerMode] = useState<RuntimeBannerMode>("none");
  const [syncLabel, setSyncLabel] = useState(() =>
    t("topbar.allAccountsSynced"),
  );
  const {
    pending: manualSyncPending,
    begin: beginManualSync,
    end: endManualSync,
    reset: resetManualSync,
    isPending: manualSyncActive,
  } = useManualSyncCounter();
  const [compactView, setCompactView] = useState<"list" | "reader">("reader");
  const [leftNavOpen, setLeftNavOpen] = useState(false);

  const { applySettingsFromBackend, updateSettings, toggleTheme } =
    useWorkspaceThemeSettings(
      settings,
      setSettings,
      collections.activeProfileId,
      Boolean(collections.activeProfile?.locked),
    );

  const {
    nextBannerMode: effectiveBannerMode,
    nextSyncLabel: effectiveSyncLabel,
  } = reconcileRuntimeSyncState({
    accounts: collections.accounts,
    bannerMode,
    syncLabel,
    lang: settings.language,
    manualSyncPending,
  });

  const {
    setProfiles,
    setActiveProfileId,
    setLaunchBehavior,
    setAccounts,
    setContacts,
    setBlacklist,
    setRules,
    clearCollections,
  } = collections;

  const [accountsHydrated, setAccountsHydrated] = useState(
    () => !collections.isDesktop,
  );
  const hydrateGenRef = useRef(0);

  const refreshProfilesAndAccounts = useCallback(async () => {
    const gen = ++hydrateGenRef.current;
    const profList = await profileApi.listProfiles();
    if (gen !== hydrateGenRef.current)
      return { ...profList, accounts: [] as EmailAccount[] };
    setProfiles(profList.profiles);
    setActiveProfileId(profList.activeProfileId);
    setLaunchBehavior(profList.launchBehavior);
    if (profList.requiresUnlock) {
      setAccountsHydrated(true);
      setOverlay({
        type: "profile-manage",
        mode: "unlock",
        targetProfileId: profList.activeProfileId,
      });
      return { ...profList, accounts: [] as EmailAccount[] };
    }
    const [appCfg, accs] = await Promise.all([
      profileApi.getAppSettings().catch(() => null),
      accountApi.listAccounts().catch(() => []),
    ]);
    if (gen === hydrateGenRef.current) {
      if (appCfg) setSettings((prev) => ({ ...prev, ...appCfg }));
      setAccounts(accs);
      setAccountsHydrated(true);
      if (
        accs.length > 0 &&
        !manualSyncActive() &&
        deriveAccountSyncState(accs).syncingAccounts.length === 0
      ) {
        const nextLang = appCfg?.language ?? getCurrentLanguage();
        setSyncLabel(resolveIdleSyncLabel(accs, nextLang));
      }
    }
    void Promise.all([
      contactApi.listContacts().catch(() => []),
      contactApi.listBlacklist().catch(() => []),
      ruleApi.listRules().catch(() => []),
    ]).then(([cnts, blks, rls]) => {
      if (gen !== hydrateGenRef.current) return;
      setContacts(cnts);
      setBlacklist(blks);
      setRules(rls);
    });
    return { ...profList, accounts: accs };
  }, [
    manualSyncActive,
    setAccounts,
    setActiveProfileId,
    setBlacklist,
    setContacts,
    setLaunchBehavior,
    setProfiles,
    setRules,
  ]);

  const markAccountsHydrating = useCallback(() => {
    hydrateGenRef.current += 1;
    setAccountsHydrated(false);
  }, []);

  const refreshAccountsOnly = useCallback(async () => {
    const accs = await accountApi.listAccounts().catch(() => []);
    setAccounts(accs);
    setAccountsHydrated(true);
    if (
      accs.length > 0 &&
      !manualSyncActive() &&
      deriveAccountSyncState(accs).syncingAccounts.length === 0
    ) {
      setSyncLabel(resolveIdleSyncLabel(accs, getCurrentLanguage()));
    }
    return accs;
  }, [manualSyncActive, setAccounts]);

  const resetLocalData = useCallback(() => {
    hydrateGenRef.current += 1;
    clearCollections();
    setAccountsHydrated(true);
    resetManualSync();
    setScreen("onboarding");
  }, [clearCollections, resetManualSync]);

  return {
    ...collections,
    accountsHydrated,
    markAccountsHydrating,
    screen,
    setScreen,
    settings,
    updateSettings,
    applySettingsFromBackend,
    toggleTheme,
    overlay,
    setOverlay,
    bannerMode: effectiveBannerMode,
    setBannerMode,
    syncLabel: effectiveSyncLabel,
    setSyncLabel,
    manualSyncPending,
    beginManualSync,
    endManualSync,
    resetManualSync,
    compactView,
    setCompactView,
    leftNavOpen,
    setLeftNavOpen,
    refreshProfilesAndAccounts,
    refreshAccountsOnly,
    resetLocalData,
  };
}
