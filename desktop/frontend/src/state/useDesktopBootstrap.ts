import { useEffect, useRef } from "react";
import { GetBootstrapState } from "../../bindings/omnimail/desktopservice";
import type { AppSettings, ThemePreference } from "../types/settings";
import type { OverlayModal, WorkspaceScreen } from "../types/ui";
import {
  parseNotificationMailIntent,
  type NotificationMailIntent,
} from "./notificationMailIntent";
import {
  parseMailtoUrl,
  resolveThemeFromPref,
  setDesktopBridgeReady,
  type MailtoPrefill,
  type StorageInfo,
} from "./storageHelpers";

export function useDesktopBootstrap(opts: {
  setStorage: (s: StorageInfo) => void;
  applySettingsFromBackend: (patch: Partial<AppSettings>) => void;
  refreshProfilesAndAccounts: () => Promise<{
    launchBehavior: "last-profile" | "ask-on-launch";
    requiresUnlock: boolean;
  }>;
  setScreen: (screen: WorkspaceScreen) => void;
  setOverlay: (ov: OverlayModal) => void;
  onTrayCompose: (prefill?: MailtoPrefill) => void;
  onOpenExternalFile: (fileName: string) => void;
  onOpenNotification: (
    target: NotificationMailIntent,
    fromBootstrap?: boolean,
  ) => void;
  onNotificationReady: (initialized: boolean) => void;
  onBootstrapReady?: () => void;
}) {
  const snapshot = useRef<ReturnType<typeof GetBootstrapState> | undefined>(
    undefined,
  );
  useEffect(() => {
    let active = true;
    // React StrictMode 会重放 effect，冷启动意图只能让后端消费一次。
    snapshot.current ??= GetBootstrapState();
    void snapshot.current
      .then(async (dto) => {
        setDesktopBridgeReady(true);
        if (!active) return;
        opts.setStorage(dto.storage);
        const pref = (
          ["light", "dark", "system"].includes(dto.preferences.themePreference)
            ? dto.preferences.themePreference
            : "system"
        ) as ThemePreference;
        opts.applySettingsFromBackend({
          themePreference: pref,
          theme: resolveThemeFromPref(pref),
          language: dto.preferences.language === "en-US" ? "en-US" : "zh-CN",
          closeToTray: dto.preferences.closeToTray,
          launchAtStartup: dto.preferences.launchAtStartup,
          silentStartToTray: Boolean(dto.preferences.silentStartToTray),
        });
        const prof = await opts.refreshProfilesAndAccounts();
        if (!active) return;
        const initialized = dto.bootstrap.initialized;
        const notification = parseNotificationMailIntent(
          dto.launchIntent.openMail,
        );
        const hasMailto = Boolean(dto.launchIntent.mailtoUrl);
        if (!initialized) opts.setScreen("onboarding");
        else if (
          !notification &&
          !hasMailto &&
          !prof.requiresUnlock &&
          prof.launchBehavior === "ask-on-launch"
        )
          opts.setOverlay({ type: "profile-manage", mode: "switch" });
        if (dto.launchIntent.mailtoUrl) {
          opts.onTrayCompose(parseMailtoUrl(dto.launchIntent.mailtoUrl));
        }
        if (dto.launchIntent.filePath)
          opts.onOpenExternalFile(dto.launchIntent.filePath);
        if (initialized && notification)
          opts.onOpenNotification(notification, true);
        opts.onNotificationReady(initialized);
        opts.onBootstrapReady?.();
      })
      .catch(() => {
        if (active) {
          void opts
            .refreshProfilesAndAccounts()
            .finally(() => opts.onBootstrapReady?.());
        }
      });
    return () => {
      active = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
}
