import type { AppSettings } from "../types/settings";
import { readStoredLanguage } from "../i18n";
import {
  THEME_PREF_STORAGE_KEY,
  readStoredDarkHtmlMode,
  resolveThemeFromPref,
} from "../state/storageHelpers";

// 浏览器演示按空间记录本机偏好。桌面端由各工作空间的设置文件管理。
function readRecord(profile: string): Partial<AppSettings> {
  try {
    const raw = localStorage.getItem("omnimail:appearance:" + profile);
    const data = raw && JSON.parse(raw);
    return data && typeof data === "object" && !Array.isArray(data) ? data : {};
  } catch {
    return {};
  }
}

export function readBrowserAppearance(
  profile: string,
  defaults?: AppSettings,
): Partial<AppSettings> {
  const stored = readRecord(profile);
  let fallbackTheme = defaults?.themePreference ?? "system";
  if (!defaults) {
    try {
      const saved = window.localStorage.getItem(THEME_PREF_STORAGE_KEY);
      if (saved === "dark" || saved === "light") fallbackTheme = saved;
    } catch {
      // 旧版没有独立偏好，受限环境使用系统主题。
    }
  }
  const themePreference =
    stored.themePreference === "light" ||
    stored.themePreference === "dark" ||
    stored.themePreference === "system"
      ? stored.themePreference
      : fallbackTheme;
  return {
    language:
      stored.language === "zh-CN" || stored.language === "en-US"
        ? stored.language
        : (defaults?.language ?? readStoredLanguage()),
    ...sharingPreferences(stored),
    themePreference,
    theme: resolveThemeFromPref(themePreference),
    darkHtmlMode:
      stored.darkHtmlMode === "paper" || stored.darkHtmlMode === "adaptive"
        ? stored.darkHtmlMode
        : (defaults?.darkHtmlMode ?? readStoredDarkHtmlMode()),
    cornerRadius:
      stored.cornerRadius === "large" || stored.cornerRadius === "small"
        ? stored.cornerRadius
        : "medium",
    spamTrashPosition:
      stored.spamTrashPosition === "bottom" ? "bottom" : "archive",
    threadOrder: stored.threadOrder === "asc" ? "asc" : "desc",
    mailListStyle: stored.mailListStyle === "divider" ? "divider" : "card",
    composeDisplayMode:
      stored.composeDisplayMode === "popup" ? "popup" : "pane",
    density: stored.density === "compact" ? "compact" : "comfortable",
    undoSendSeconds:
      stored.undoSendSeconds === 5 || stored.undoSendSeconds === 20
        ? stored.undoSendSeconds
        : 10,
  };
}

export function saveBrowserAppearance(profile: string, settings: AppSettings) {
  const { cornerRadius, spamTrashPosition, mailListStyle, density } = settings;
  try {
    localStorage.setItem(
      "omnimail:appearance:" + profile,
      JSON.stringify({
        ...sharingPreferences(settings),
        language: settings.language,
        themePreference: settings.themePreference,
        darkHtmlMode: settings.darkHtmlMode ?? "adaptive",
        undoSendSeconds: settings.undoSendSeconds,
        cornerRadius,
        spamTrashPosition,
        threadOrder: settings.threadOrder,
        mailListStyle,
        composeDisplayMode: settings.composeDisplayMode,
        density,
      }),
    );
  } catch {
    /* 受限环境沿用当前会话设置。 */
  }
}

function sharingPreferences(value: Partial<AppSettings>) {
  return {
    aiPersonalMemory:
      typeof value.aiPersonalMemory === "string"
        ? value.aiPersonalMemory.slice(0, 2000).trim()
        : "",
    aiIncludeSenderAndAttachments: value.aiIncludeSenderAndAttachments === true,
    aiIncludeSenderName: value.aiIncludeSenderName === true,
    aiIncludeRecipientNames: value.aiIncludeRecipientNames === true,
    aiIncludeCcNames: value.aiIncludeCcNames === true,
    aiIncludeSentAt: value.aiIncludeSentAt === true,
    aiIncludePriority: value.aiIncludePriority === true,
    aiIncludeChatHistory: value.aiIncludeChatHistory !== false,
  };
}
