import {
  readBrowserAppearance,
  saveBrowserAppearance,
} from "./browserAppearance";
import type {
  CreateProfileRequest,
  ProfileSummary,
  UpdateProfileRequest,
} from "../../bindings/omnimail/internal/profilemgr/models";
import { INITIAL_SETTINGS } from "../data/settingsDefaults";
import { t } from "../i18n";
import { resolveThemeFromPref } from "../state/storageHelpers";
import type { AppSettings } from "../types/settings";

let profiles: ProfileSummary[] = [
  {
    id: "personal",
    name: "个人工作空间",
    badge: "个",
    color: "#141E2E",
    profileDir: "%LOCALAPPDATA%\\OmniMail\\Data\\profiles\\personal",
    themePreference: "system",
    pinEnabled: false,
    locked: false,
    accountCount: 4,
    createdAt: "2026-11-22T10:00:00Z",
    lastActiveAt: "2026-11-22T21:20:00Z",
  },
];
let activeId = "personal";
let launch: "last-profile" | "ask-on-launch" = "last-profile";
// 即使浏览器限制存储，也要在本次会话内保留每个空间的独立设置。
const snapshots = new Map<string, AppSettings>();
let settings: AppSettings | undefined;

function currentSettings() {
  // 桌面端导入服务时无需读取演示环境的偏好。
  return (settings ??= {
    ...INITIAL_SETTINGS,
    ...readBrowserAppearance(activeId),
  });
}

export const browserProfileState = {
  list() {
    return {
      activeProfileId: activeId,
      launchBehavior: launch,
      requiresUnlock: false,
      profiles,
    };
  },
  create(req: CreateProfileRequest): ProfileSummary {
    const item: ProfileSummary = {
      id: `prof-${crypto.randomUUID()}`,
      name: req.name,
      badge: req.badge || req.name.slice(0, 1) || t("common.newBadge"),
      color: req.color || "#2563EB",
      profileDir: `%LOCALAPPDATA%\\OmniMail\\Data\\profiles\\${req.name}`,
      themePreference: req.themePreference || "system",
      pinEnabled: Boolean(req.pin),
      locked: false,
      accountCount: 0,
      createdAt: new Date().toISOString(),
      lastActiveAt: new Date().toISOString(),
    };
    const pref =
      req.themePreference === "light" || req.themePreference === "dark"
        ? req.themePreference
        : "system";
    snapshots.set(item.id, {
      ...INITIAL_SETTINGS,
      themePreference: pref,
      theme: resolveThemeFromPref(pref),
    });
    profiles = [...profiles, item];
    return item;
  },
  update(req: UpdateProfileRequest): ProfileSummary {
    if (req.launchBehavior)
      launch =
        req.launchBehavior === "ask-on-launch"
          ? "ask-on-launch"
          : "last-profile";
    const patch: Partial<ProfileSummary> = {};
    if (req.name) patch.name = req.name;
    if (req.badge) patch.badge = req.badge;
    if (req.color) patch.color = req.color;
    profiles = profiles.map((p) => (p.id === req.id ? { ...p, ...patch } : p));
    return profiles.find((p) => p.id === req.id) ?? profiles[0];
  },
  switchTo(profileId: string) {
    snapshots.set(activeId, currentSettings());
    activeId = profileId;
    const saved = snapshots.get(profileId) ?? {
      ...INITIAL_SETTINGS,
      ...readBrowserAppearance(profileId, INITIAL_SETTINGS),
    };
    settings = { ...saved, theme: resolveThemeFromPref(saved.themePreference) };
    const found = profiles.find((p) => p.id === profileId) ?? profiles[0];
    return { profile: found, settings };
  },
  remove(profileId: string) {
    snapshots.delete(profileId);
    profiles = profiles.filter((p) => p.id !== profileId);
  },
  getSettings() {
    return currentSettings();
  },
  updateSettings(profileId: string, patch: Partial<AppSettings>) {
    if (profileId !== activeId) {
      throw new Error("活动空间已切换，请重新打开设置");
    }
    settings = { ...currentSettings(), ...patch };
    saveBrowserAppearance(activeId, settings);
    return settings;
  },
};
