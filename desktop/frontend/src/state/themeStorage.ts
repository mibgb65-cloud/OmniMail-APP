import { SaveThemePreference } from "../../bindings/omnimail/desktopservice";
import { INITIAL_SETTINGS } from "../data/settingsDefaults";
import { persistLocalLanguage, readStoredLanguage } from "../i18n";
import { profileApi } from "../services/backendClient";
import type {
  AppSettings,
  DarkHtmlMode,
  LanguageCode,
  ThemeMode,
  ThemePreference,
} from "../types/settings";
import { syncDesktopPreferences } from "./desktopActions";
import {
  DARK_HTML_MODE_STORAGE_KEY,
  THEME_PREF_STORAGE_KEY,
  THEME_STORAGE_KEY,
  isWailsDesktop,
  readStoredDarkHtmlMode,
  resolveThemeFromPref,
} from "./storageHelpers";

export function persistLocalDarkHtmlMode(mode: DarkHtmlMode) {
  try {
    window.localStorage.setItem(DARK_HTML_MODE_STORAGE_KEY, mode);
  } catch {
    // 忽略受限存储环境异常
  }
}

export function readInitialThemeState(): {
  theme: ThemeMode;
  themePreference: ThemePreference;
  darkHtmlMode: DarkHtmlMode;
  language: LanguageCode;
} {
  let pref: ThemePreference = INITIAL_SETTINGS.themePreference;
  if (typeof window !== "undefined") {
    try {
      const saved = window.localStorage.getItem(THEME_PREF_STORAGE_KEY);
      if (saved === "light" || saved === "dark" || saved === "system") {
        pref = saved;
      }
    } catch {
      // 忽略受限存储环境异常
    }
  }
  const attr =
    typeof document !== "undefined"
      ? document.documentElement.getAttribute("data-theme")
      : null;
  const resolved: ThemeMode =
    attr === "dark" || attr === "light" ? attr : resolveThemeFromPref(pref);
  return {
    theme: resolved,
    themePreference: pref,
    darkHtmlMode: readStoredDarkHtmlMode(),
    language: readStoredLanguage(),
  };
}

export function persistLocalTheme(pref: ThemePreference, resolved: ThemeMode) {
  try {
    window.localStorage.setItem(THEME_PREF_STORAGE_KEY, pref);
    window.localStorage.setItem(THEME_STORAGE_KEY, resolved);
  } catch {
    // 忽略受限存储环境异常
  }
  if (isWailsDesktop()) void SaveThemePreference(pref).catch(() => undefined);
}

let persistDebounceTimer = 0;
let pendingPatch: Partial<AppSettings> = {};
let pendingProfileId = "";
let activeSettingsProfileId = "";

// 由工作区状态同步当前活动空间，用于拦截切换后延迟到达的本地外观写入。
export function setActiveSettingsProfile(profileId: string) {
  activeSettingsProfileId = profileId;
}

export function scheduleSettingsPersist(
  profileId: string,
  merged: AppSettings,
  persistPatch: Partial<AppSettings>,
) {
  if (!profileId) return;
  if (activeSettingsProfileId && profileId !== activeSettingsProfileId) return;
  persistLocalLanguage(merged.language);
  persistLocalDarkHtmlMode(merged.darkHtmlMode ?? "adaptive");
  if (pendingProfileId && pendingProfileId !== profileId) pendingPatch = {};
  pendingProfileId = profileId;
  pendingPatch = { ...pendingPatch, ...persistPatch };
  window.clearTimeout(persistDebounceTimer);
  persistDebounceTimer = window.setTimeout(() => {
    const targetProfileId = pendingProfileId;
    const changes = pendingPatch;
    pendingPatch = {};
    pendingProfileId = "";
    if (!targetProfileId) return;
    const stale =
      activeSettingsProfileId !== "" &&
      targetProfileId !== activeSettingsProfileId;
    if (!stale) {
      persistLocalTheme(merged.themePreference, merged.theme);
      persistLocalLanguage(merged.language);
      persistLocalDarkHtmlMode(merged.darkHtmlMode ?? "adaptive");
      void syncDesktopPreferences(merged);
    }
    void profileApi
      .updateAppSettings(targetProfileId, changes)
      .catch(() => undefined);
  }, 220);
}

let lastPointer = { x: 0, y: 0, ts: 0 };

if (typeof window !== "undefined") {
  const recordPointer = (e: MouseEvent | PointerEvent) => {
    if (e.clientX === 0 && e.clientY === 0) return;
    lastPointer = { x: e.clientX, y: e.clientY, ts: Date.now() };
  };
  window.addEventListener("pointerdown", recordPointer, {
    passive: true,
    capture: true,
  });
  window.addEventListener("click", recordPointer, {
    passive: true,
    capture: true,
  });
}

export function resolveThemeOrigin(): { x: number; y: number } {
  if (Date.now() - lastPointer.ts < 900) {
    return { x: lastPointer.x, y: lastPointer.y };
  }
  const seg =
    document.querySelector(".settings-theme-options") ??
    document.querySelector(".topbar-settings-btn");
  if (seg) {
    const r = seg.getBoundingClientRect();
    return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
  }
  return { x: Math.max(40, window.innerWidth - 88), y: 36 };
}
