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
import type {
  AppSettings,
  ThemeMode,
  ThemePreference,
} from "../types/settings";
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
) {
  const profileIdRef = useRef(profileId);
  const previousProfileRef = useRef(profileId);
  useLayoutEffect(() => {
    profileIdRef.current = profileId;
    if (previousProfileRef.current !== profileId) {
      previousProfileRef.current = profileId;
      cancelThemeTransition();
      syncThemeDocument(settings.theme);
    }
  }, [profileId, settings.theme]);
  useEffect(() => {
    setActiveSettingsProfile(profileId);
  }, [profileId]);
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

  useEffect(() => {
    if (settings.themePreference !== "system" || !window.matchMedia) return;
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const onChange = () => {
      if (profileIdRef.current !== profileId) return;
      const next: ThemeMode = mq.matches ? "dark" : "light";
      runThemeTransition(next, (finalTheme) => {
        if (profileIdRef.current !== profileId) return;
        startTransition(() => {
          setSettings((prev) => {
            if (profileIdRef.current !== profileId) return prev;
            return { ...prev, theme: finalTheme };
          });
        });
      });
    };
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, [profileId, settings.themePreference, setSettings]);

  const applySettingsFromBackend = useCallback(
    (patch: Partial<AppSettings>, forProfileId?: string) => {
      const origin = forProfileId ?? profileId;
      if (origin !== profileId || profileIdRef.current !== profileId) return;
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
      if (patch.language) setCurrentLanguage(patch.language, true);
      let nextPref: ThemePreference | undefined = patch.themePreference;
      if (!nextPref && patch.theme) nextPref = patch.theme;
      const nextResolved: ThemeMode | undefined = nextPref
        ? resolveThemeFromPref(nextPref)
        : patch.theme;

      if (nextResolved) {
        runThemeTransition(nextResolved, (finalTheme) => {
          if (profileIdRef.current !== profileId) return;
          const finalPref: ThemePreference =
            nextPref === "system" ? "system" : finalTheme;
          const finalPatch: Partial<AppSettings> = {
            ...patch,
            themePreference: finalPref,
            theme: finalTheme,
          };
          startTransition(() => {
            setSettings((prev) => {
              if (profileIdRef.current !== profileId) return prev;
              const merged: AppSettings = { ...prev, ...finalPatch };
              scheduleSettingsPersist(profileId, merged, finalPatch);
              return merged;
            });
          });
        });
        return;
      }

      setSettings((prev) => {
        if (profileIdRef.current !== profileId) return prev;
        const merged: AppSettings = { ...prev, ...patch };
        scheduleSettingsPersist(profileId, merged, patch);
        return merged;
      });
    },
    [profileId, setSettings],
  );

  const toggleTheme = useCallback(() => {
    const nextTheme: ThemeMode =
      getEffectiveTheme() === "light" ? "dark" : "light";
    updateSettings({ theme: nextTheme, themePreference: nextTheme });
  }, [updateSettings]);

  return { applySettingsFromBackend, updateSettings, toggleTheme };
}
