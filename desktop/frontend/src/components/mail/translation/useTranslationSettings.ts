import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError, profileApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { AppSettings } from "../../../types/settings";

export type TranslationSettingsPatch = Partial<
  Pick<
    AppSettings,
    | "translationEnabled"
    | "translationProvider"
    | "translationEndpoint"
    | "translationLibreEndpoint"
    | "translationTimeoutSec"
  >
>;

export function useTranslationSettings() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const save = async (patch: TranslationSettingsPatch) => {
    const profileId = workspace.activeProfileId;
    setSaving(true);
    setError("");
    try {
      const next = await profileApi.updateAppSettings(profileId, patch);
      const persisted = { ...patch };
      if (patch.translationEndpoint !== undefined)
        persisted.translationEndpoint = next.translationEndpoint;
      if (patch.translationLibreEndpoint !== undefined)
        persisted.translationLibreEndpoint = next.translationLibreEndpoint;
      workspace.applySettingsFromBackend(persisted, profileId);
    } catch (err) {
      setError(parseBackendError(err).message || t("settings.transSaveFailed"));
    } finally {
      setSaving(false);
    }
  };
  return { saving, save, error };
}
