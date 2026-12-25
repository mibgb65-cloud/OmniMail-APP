import type { AppSettingsPatch } from "../../bindings/omnimail/internal/config/models";
import type {
  CreateProfileRequest,
  ProfileSummary,
  UpdateProfileRequest,
} from "../../bindings/omnimail/internal/profilemgr/models";
import * as ProfileService from "../../bindings/omnimail/services/profileservice";
import {
  canEditSettings,
  flushPendingSettings,
  setActiveSettingsProfile,
} from "../state/pendingSettings";
import { isWailsDesktop } from "../state/storageHelpers";
import type { AppSettings, ProxySettings } from "../types/settings";
import { browserProfileState } from "./profileBrowserState";
import { mapBackendSettings } from "./settingsMapper";

export { mapBackendSettings };
export type { CreateProfileRequest, ProfileSummary, UpdateProfileRequest };

export interface NormalizedProfileList {
  activeProfileId: string;
  launchBehavior: "last-profile" | "ask-on-launch";
  requiresUnlock: boolean;
  profiles: ProfileSummary[];
}

export const profileApi = {
  async listProfiles(): Promise<NormalizedProfileList> {
    if (!isWailsDesktop()) return browserProfileState.list();
    const res = await ProfileService.ListProfiles();
    return {
      activeProfileId: res.activeProfileId || "personal",
      launchBehavior:
        res.launchBehavior === "ask-on-launch"
          ? "ask-on-launch"
          : "last-profile",
      requiresUnlock: Boolean(res.requiresUnlock),
      profiles: res.profiles ?? [],
    };
  },

  async createProfile(req: CreateProfileRequest): Promise<ProfileSummary> {
    await flushPendingSettings();
    if (!isWailsDesktop()) return browserProfileState.create(req);
    return ProfileService.CreateProfile(req);
  },

  async updateProfile(req: UpdateProfileRequest): Promise<ProfileSummary> {
    if (!isWailsDesktop()) return browserProfileState.update(req);
    return ProfileService.UpdateProfile(req);
  },
  async switchProfile(
    profileId: string,
    pin = "",
  ): Promise<{ profile: ProfileSummary; settings: AppSettings }> {
    await flushPendingSettings();
    if (!isWailsDesktop()) {
      const result = browserProfileState.switchTo(profileId);
      setActiveSettingsProfile(profileId);
      return result;
    }
    const res = await ProfileService.SwitchProfile(profileId, pin);
    setActiveSettingsProfile(profileId);
    return {
      profile: res.profile,
      settings: mapBackendSettings(
        res.settings as unknown as Partial<AppSettings>,
      ),
    };
  },

  async lockProfile(profileId: string): Promise<void> {
    if (!isWailsDesktop()) return;
    // 锁定优先，保存失败或尚未返回都不能阻塞锁定和下一次解锁。
    void flushPendingSettings().catch(() => undefined);
    await ProfileService.LockProfile(profileId);
    if (canEditSettings(profileId)) setActiveSettingsProfile(profileId, true);
  },
  async deleteProfile(
    profileId: string,
    deleteLocalFiles: boolean,
    pin = "",
  ): Promise<void> {
    if (!isWailsDesktop()) {
      browserProfileState.remove(profileId);
      return;
    }
    await ProfileService.DeleteProfile(profileId, deleteLocalFiles, pin);
  },

  async exportBackup(
    profileId: string,
    includeAttachments: boolean,
    includeSecrets = false,
    exportPassword = "",
  ): Promise<string> {
    if (!isWailsDesktop())
      return "D:\\OmniMailData\\exports\\backup-preview.zip";
    return ProfileService.ExportProfileBackup(profileId, {
      useSaveDialog: true,
      includeAttachments,
      includeSecrets,
      exportPassword,
    });
  },

  async getAppSettings(): Promise<AppSettings> {
    if (!isWailsDesktop()) return browserProfileState.getSettings();
    const raw = await ProfileService.GetAppSettings();
    return mapBackendSettings(raw as unknown as Partial<AppSettings>);
  },

  async getProxyStatus() {
    if (!isWailsDesktop()) {
      return { detectedSystemProxy: "", systemProxyEnabled: false };
    }
    return ProfileService.GetProxyStatus();
  },

  async testProxyConnection(draft: ProxySettings) {
    if (!isWailsDesktop()) {
      return { ok: false, latencyMs: 0, route: "", errorCode: "DESKTOP_ONLY" };
    }
    return ProfileService.TestProxyConnection(
      draft.proxyMode,
      draft.proxyProtocol,
      draft.proxyAddress,
    );
  },

  async updateAppSettings(
    profileId: string,
    patch: Partial<AppSettings>,
  ): Promise<AppSettings> {
    if (!isWailsDesktop()) {
      return browserProfileState.updateSettings(profileId, patch);
    }
    const raw = await ProfileService.UpdateAppSettings(
      profileId,
      patch as unknown as AppSettingsPatch,
    );
    return mapBackendSettings(raw as unknown as Partial<AppSettings>);
  },
};
