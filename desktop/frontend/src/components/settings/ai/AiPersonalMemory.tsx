import { useState } from "react";
import { useI18n } from "../../../i18n";
import { profileApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Button } from "../../ui/button";

export function AiPersonalMemory() {
  const { t } = useI18n();
  const { workspace, toastStore } = useApp();
  const saved = workspace.settings.aiPersonalMemory;
  const [draft, setDraft] = useState<string>();
  const [saving, setSaving] = useState(false);
  const text = draft ?? saved;
  const dirty = text.trim() !== saved;
  const title = t("settings.aiPersonalMemory");
  const save = async () => {
    setSaving(true);
    try {
      const profileId = workspace.activeProfileId;
      const { aiPersonalMemory } = await profileApi.updateAppSettings(
        profileId,
        { aiPersonalMemory: text.trim() },
      );
      workspace.applySettingsFromBackend({ aiPersonalMemory }, profileId);
      setDraft(undefined);
      toastStore.pushToast({
        tone: "success",
        title: t(
          aiPersonalMemory
            ? "settings.aiMemorySaved"
            : "settings.aiMemoryCleared",
        ),
      });
    } catch {
      toastStore.pushToast({
        tone: "warning",
        title: t("settings.aiMemoryFailed"),
      });
    } finally {
      setSaving(false);
    }
  };
  return (
    <section className="settings-card ai-memory-editor" aria-label={title}>
      <div className="settings-section-head">
        <h3 className="settings-section-title">{title}</h3>
        <div className="settings-field-description text-xs">
          {t("settings.aiMemoryHint")}
        </div>
      </div>
      <FadeTextarea
        aria-label={title}
        className="textarea"
        rows={5}
        maxLength={2000}
        placeholder={t("settings.aiMemoryPlaceholder")}
        value={text}
        disabled={saving}
        onChange={(event) => setDraft(event.target.value)}
      />
      <div className="row-between ai-memory-actions">
        <span className="text-xs text-muted">
          {text.length} / 2000 {dirty && t("settings.unsavedSettings")}
        </span>
        <div className="settings-actions">
          <Button
            variant="ghost"
            size="sm"
            disabled={saving || !text}
            onClick={() => setDraft("")}
          >
            {t("common.clear")}
          </Button>
          <Button
            size="sm"
            disabled={saving || !dirty}
            onClick={() => void save()}
          >
            {t(saving ? "settings.aiSaveConfigLoading" : "common.save")}
          </Button>
        </div>
      </div>
    </section>
  );
}
