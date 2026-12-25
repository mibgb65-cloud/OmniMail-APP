import {
  startTransition,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  type Dispatch,
  type SetStateAction,
} from "react";
import { setCurrentLanguage } from "../i18n";
import type { AppSettings, ThemeMode } from "../types/settings";
import { canEditSettings } from "./pendingSettings";
import { resolveThemeFromPref } from "./storageHelpers";
import {
  scheduleSettingsPersist,
  setActiveSettingsProfile,
} from "./themeStorage";
import {
  cancelThemeTransition,
  getEffectiveTheme,
  runThemeTransition,
  syncThemeDocument,
} from "./themeTransition";

export function useWorkspaceThemeSettings(
  settings: AppSettings,
  setSettings: Dispatch<SetStateAction<AppSettings>>,
  profileId: string,
  locked = false,
) {
  const profileIdRef = useRef(profileId);
  const settingsRef = useRef(settings);
  useLayoutEffect(() => {
    settingsRef.current = settings;
  }, [settings]);
  useLayoutEffect(() => {
    setActiveSettingsProfile(profileId, locked);
  }, [profileId, locked]);
  useLayoutEffect(() => {
    if (profileIdRef.current !== profileId) {
      profileIdRef.current = profileId;
      cancelThemeTransition();
      syncThemeDocument(settings.theme);
    }
  }, [profileId, settings.theme]);
  useLayoutEffect(() => {
    document.documentElement.dataset.radius = settings.cornerRadius ?? "medium";
  }, [settings.cornerRadius]);
  useEffect(() => {
    const root = document.documentElement;
    if (
      root.getAttribute("data-theme") !== settings.theme ||
      root.style.colorScheme !== settings.theme
    ) {
      syncThemeDocument(settings.theme);
    }
  }, [settings.theme]);

  useEffect(() => {
    setCurrentLanguage(settings.language, true);
  }, [settings.language]);

  const showTheme = useCallback(
    (next: ThemeMode) => {
      runThemeTransition(next, (theme) => {
        if (profileIdRef.current !== profileId) return;
        startTransition(() => {
          setSettings((prev) => {
            if (profileIdRef.current !== profileId || prev.theme === theme)
              return prev;
            return { ...prev, theme };
          });
        });
      });
    },
    [profileId, setSettings],
  );

  useEffect(() => {
    if (settings.themePreference !== "system" || !window.matchMedia) return;
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const onChange = () => {
      if (
        profileIdRef.current !== profileId ||
        settingsRef.current.themePreference !== "system"
      )
        return;
      showTheme(mq.matches ? "dark" : "light");
    };
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, [profileId, settings.themePreference, showTheme]);

  const applySettingsFromBackend = useCallback(
    (patch: Partial<AppSettings>, forProfileId?: string) => {
      const origin = forProfileId ?? profileId;
      if (origin !== profileId || profileIdRef.current !== profileId) return;
      settingsRef.current = { ...settingsRef.current, ...patch };
      if (patch.language) setCurrentLanguage(patch.language, true);
      setSettings((prev) => {
        if (profileIdRef.current !== profileId) return prev;
        return { ...prev, ...patch };
      });
    },
    [profileId, setSettings],
  );

  const updateSettings = useCallback(
    (patch: Partial<AppSettings>, forProfileId?: string) => {
      const origin = forProfileId ?? profileId;
      if (origin !== profileId || profileIdRef.current !== profileId) return;
      if (!canEditSettings(profileId)) return;
      // 选择时就登记偏好。动画可能被切换空间取消，只在结束时同步渲染主题。
      const { theme, ...changes } = patch;
      const preference = changes.themePreference ?? theme;
      if (preference) changes.themePreference = preference;
      const next = { ...settingsRef.current, ...changes };
      next.theme = resolveThemeFromPref(next.themePreference);
      scheduleSettingsPersist(
        profileId,
        next,
        preference ? { ...changes, theme: next.theme } : changes,
      );
      applySettingsFromBackend(changes, origin);
      if (preference) showTheme(next.theme);
    },
    [applySettingsFromBackend, profileId, showTheme],
  );

  const toggleTheme = useCallback(() => {
    const nextTheme: ThemeMode =
      getEffectiveTheme() === "light" ? "dark" : "light";
    updateSettings({ theme: nextTheme, themePreference: nextTheme });
  }, [updateSettings]);

  return { applySettingsFromBackend, updateSettings, toggleTheme };
}
