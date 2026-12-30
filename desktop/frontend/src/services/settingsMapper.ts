import { INITIAL_SETTINGS } from "../data/settingsDefaults";
import {
  readStoredDarkHtmlMode,
  resolveThemeFromPref,
} from "../state/storageHelpers";
import type { AppSettings, ThemePreference } from "../types/settings";

export function mapBackendSettings(raw: Partial<AppSettings>): AppSettings {
  const pref = (
    raw.themePreference === "light" ||
    raw.themePreference === "dark" ||
    raw.themePreference === "system"
      ? raw.themePreference
      : "system"
  ) as ThemePreference;
  return {
    ...INITIAL_SETTINGS,
    ...raw,
    proxyMode:
      raw.proxyMode === "custom" || raw.proxyMode === "off"
        ? raw.proxyMode
        : "system",
    proxyProtocol: raw.proxyProtocol === "socks5" ? "socks5" : "http",
    proxyAddress: raw.proxyAddress ?? "",
    otpEngine: raw.otpEngine === "local" ? "local" : "clairic",
    themePreference: pref,
    theme: resolveThemeFromPref(pref),
    darkHtmlMode: raw.darkHtmlMode ?? readStoredDarkHtmlMode(),
    cornerRadius:
      raw.cornerRadius === "small" || raw.cornerRadius === "large"
        ? raw.cornerRadius
        : "medium",
    spamTrashPosition:
      raw.spamTrashPosition === "bottom" ? "bottom" : "archive",
    threadOrder: raw.threadOrder === "asc" ? "asc" : "desc",
    mailListStyle: raw.mailListStyle === "divider" ? "divider" : "card",
    composeDisplayMode: raw.composeDisplayMode === "popup" ? "popup" : "pane",
    offlineRetentionDays:
      raw.offlineRetentionDays === 0 ||
      raw.offlineRetentionDays === 30 ||
      raw.offlineRetentionDays === 180 ||
      raw.offlineRetentionDays === 365
        ? raw.offlineRetentionDays
        : 90,
    undoSendSeconds:
      raw.undoSendSeconds === 5 || raw.undoSendSeconds === 20
        ? raw.undoSendSeconds
        : 10,
    mcpEnabled: Boolean(raw.mcpEnabled),
    mcpPort:
      raw.mcpPort && raw.mcpPort >= 1024 && raw.mcpPort <= 65535
        ? Math.floor(raw.mcpPort)
        : 42891,
    mcpPaused: Boolean(raw.mcpPaused),
    agentActiveEngine:
      raw.agentActiveEngine === "codex" ||
      raw.agentActiveEngine === "codebuddy" ||
      raw.agentActiveEngine === "claude" ||
      raw.agentActiveEngine === "agy"
        ? raw.agentActiveEngine
        : "omni",
    agentDefaultCliEngine:
      raw.agentDefaultCliEngine === "codex" ||
      raw.agentDefaultCliEngine === "codebuddy" ||
      raw.agentDefaultCliEngine === "claude" ||
      raw.agentDefaultCliEngine === "agy"
        ? raw.agentDefaultCliEngine
        : raw.agentActiveEngine === "codex" ||
            raw.agentActiveEngine === "codebuddy" ||
            raw.agentActiveEngine === "claude" ||
            raw.agentActiveEngine === "agy"
          ? raw.agentActiveEngine
          : "codex",
    agentCredentialMode:
      raw.agentCredentialMode === "isolated" ? "isolated" : "reuse_local",
    omniAdvancedPermissions: raw.omniAdvancedPermissions ?? true,
    agentKnowledgeDir: raw.agentKnowledgeDir ?? "",
    agentCodebuddyAuthMode:
      raw.agentCodebuddyAuthMode === "selfhosted" ||
      raw.agentCodebuddyAuthMode === "ioa" ||
      raw.agentCodebuddyAuthMode === "external"
        ? raw.agentCodebuddyAuthMode
        : "internal",
    agentCodebuddyEndpoint: raw.agentCodebuddyEndpoint ?? "",
  };
}
