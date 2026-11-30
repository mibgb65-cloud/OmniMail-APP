export type ClientPlatform = "darwin" | "windows" | "other";

export interface NavigatorPlatformHint {
  userAgent?: string;
  platform?: string;
}

export function detectClientPlatform(
  buildPlatform?: string,
  navOverride?: NavigatorPlatformHint,
): ClientPlatform {
  const raw = (buildPlatform ?? "").trim().toLowerCase();
  if (raw === "darwin" || raw === "macos" || raw === "mac") {
    return "darwin";
  }
  if (raw === "windows" || raw === "win32") {
    return "windows";
  }
  if (raw && raw !== "unknown" && raw !== "dev") {
    return "other";
  }

  const nav: NavigatorPlatformHint | undefined =
    navOverride ??
    (typeof navigator !== "undefined"
      ? { userAgent: navigator.userAgent, platform: navigator.platform }
      : undefined);

  const combined = `${nav?.platform ?? ""} ${nav?.userAgent ?? ""}`;
  if (/mac|iphone|ipad|ipod/i.test(combined)) {
    return "darwin";
  }
  if (/win/i.test(combined)) {
    return "windows";
  }
  return "other";
}

export function isMacClient(buildPlatform?: string): boolean {
  if (buildPlatform && buildPlatform.trim() !== "") {
    return detectClientPlatform(buildPlatform) === "darwin";
  }
  if (typeof document !== "undefined") {
    const attr = document.documentElement.getAttribute("data-platform");
    if (attr === "darwin") return true;
    if (attr === "windows" || attr === "other") return false;
  }
  return detectClientPlatform() === "darwin";
}

export function formatPlatformShortcut(
  shortcut: string,
  isMac: boolean,
): string {
  if (!isMac || !shortcut) return shortcut;
  const trimmed = shortcut.trim();
  if (!trimmed || trimmed.includes("/")) return shortcut;

  const tokens = trimmed.split(/\s*\+\s*|\s+/).filter(Boolean);
  if (tokens.length < 2) return shortcut;

  let hasCtrlOrCmd = false;
  let hasShift = false;
  let hasAlt = false;
  const keys: string[] = [];

  for (const tok of tokens) {
    const low = tok.toLowerCase();
    if (
      low === "ctrl" ||
      low === "control" ||
      low === "cmd" ||
      low === "command" ||
      low === "meta" ||
      tok === "⌘"
    ) {
      hasCtrlOrCmd = true;
    } else if (low === "shift" || tok === "⇧") {
      hasShift = true;
    } else if (
      low === "alt" ||
      low === "option" ||
      low === "opt" ||
      tok === "⌥"
    ) {
      hasAlt = true;
    } else {
      keys.push(tok);
    }
  }

  if (!hasCtrlOrCmd && !hasShift && !hasAlt) {
    return shortcut;
  }
  if (keys.length === 0) {
    return shortcut;
  }

  const tail = keys.join("+");
  if (hasAlt && !hasCtrlOrCmd && !hasShift) {
    return `Option+${tail}`;
  }

  let prefix = "";
  if (hasAlt) prefix += "⌥";
  if (hasShift) prefix += "⇧";
  if (hasCtrlOrCmd) prefix += "⌘";
  return `${prefix}${tail}`;
}

export function adaptShortcutKeys(keys: string[], isMac: boolean): string[] {
  if (!isMac) return keys;
  return keys.map((key) => {
    const low = key.trim().toLowerCase();
    if (
      low === "ctrl" ||
      low === "control" ||
      low === "cmd" ||
      low === "command"
    ) {
      return "⌘";
    }
    if (low === "alt" || low === "opt" || low === "option") {
      return "Option";
    }
    if (low === "shift") {
      return "⇧";
    }
    return key;
  });
}
