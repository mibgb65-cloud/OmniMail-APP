import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError, profileApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";

export function OAuthClientIdCard() {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const [outlookClientId, setOutlookClientId] = useState(
    workspace.settings.oauthOutlookClientId ?? "",
  );
  const [googleClientId, setGoogleClientId] = useState(
    workspace.settings.oauthGoogleClientId ?? "",
  );
  const [saving, setSaving] = useState(false);

  const handleSave = async () => {
    setSaving(true);
    try {
      const next = await profileApi.updateAppSettings({
        oauthOutlookClientId: outlookClientId.trim(),
        oauthGoogleClientId: googleClientId.trim(),
      });
      workspace.updateSettings({
        oauthOutlookClientId: next.oauthOutlookClientId ?? "",
        oauthGoogleClientId: next.oauthGoogleClientId ?? "",
      });
      toastStore.pushToast({
        tone: "success",
        title: t("settings.oauthSavedToast"),
      });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="settings-card"
      style={{ display: "flex", flexDirection: "column", gap: 10 }}
    >
      <div className="row-between" style={{ gap: 10 }}>
        <div>
          <strong style={{ fontSize: 14 }}>
            {t("settings.oauthByoTitle")}
          </strong>
          <div className="text-xs text-muted" style={{ marginTop: 2 }}>
            {t("settings.oauthByoDesc")}
          </div>
        </div>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={saving}
          onClick={() => void handleSave()}
        >
          {t("settings.oauthSaveBtn")}
        </button>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 4 }}>
        <label className="text-xs" style={{ fontWeight: 600 }}>
          {t("settings.oauthOutlookIdLabel")}
        </label>
        <input
          type="text"
          className="input"
          spellCheck={false}
          autoComplete="off"
          value={outlookClientId}
          placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          onChange={(e) => setOutlookClientId(e.target.value)}
        />
        <div className="text-xs text-muted">
          {t("settings.oauthOutlookIdHint")}
        </div>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 4 }}>
        <label className="text-xs" style={{ fontWeight: 600 }}>
          {t("settings.oauthGoogleIdLabel")}
        </label>
        <input
          type="text"
          className="input"
          spellCheck={false}
          autoComplete="off"
          value={googleClientId}
          placeholder="xxxxxxxxxxxx-xxxxxxxxxxxxxxxx.apps.googleusercontent.com"
          onChange={(e) => setGoogleClientId(e.target.value)}
        />
        <div className="text-xs text-muted">
          {t("settings.oauthGoogleIdHint")}
        </div>
      </div>
    </div>
  );
}
