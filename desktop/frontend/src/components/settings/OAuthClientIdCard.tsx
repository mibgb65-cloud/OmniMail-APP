import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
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
    const profileId = workspace.activeProfileId;
    setSaving(true);
    try {
      const next = await profileApi.updateAppSettings(profileId, {
        oauthOutlookClientId: outlookClientId.trim(),
        oauthGoogleClientId: googleClientId.trim(),
      });
      workspace.updateSettings(
        {
          oauthOutlookClientId: next.oauthOutlookClientId ?? "",
          oauthGoogleClientId: next.oauthGoogleClientId ?? "",
        },
        profileId,
      );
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
    <div className="settings-card oauth-client-fields">
      <div className="text-xs text-muted">{t("settings.oauthByoDesc")}</div>

      <div className="settings-field">
        <Label
          htmlFor="oauth-outlook-client-id"
          className="settings-field-title"
        >
          {t("settings.oauthOutlookIdLabel")}
        </Label>
        <Input
          id="oauth-outlook-client-id"
          aria-describedby="oauth-outlook-hint"
          type="text"
          spellCheck={false}
          autoComplete="off"
          value={outlookClientId}
          placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          onChange={(e) => setOutlookClientId(e.target.value)}
        />
        <div id="oauth-outlook-hint" className="text-xs text-muted">
          {t("settings.oauthOutlookIdHint")}
        </div>
      </div>

      <div className="settings-field">
        <Label
          htmlFor="oauth-google-client-id"
          className="settings-field-title"
        >
          {t("settings.oauthGoogleIdLabel")}
        </Label>
        <Input
          id="oauth-google-client-id"
          aria-describedby="oauth-google-hint"
          type="text"
          spellCheck={false}
          autoComplete="off"
          value={googleClientId}
          placeholder="xxxxxxxxxxxx-xxxxxxxxxxxxxxxx.apps.googleusercontent.com"
          onChange={(e) => setGoogleClientId(e.target.value)}
        />
        <div id="oauth-google-hint" className="text-xs text-muted">
          {t("settings.oauthGoogleIdHint")}
        </div>
      </div>
      <div className="settings-actions">
        <Button size="sm" disabled={saving} onClick={handleSave}>
          {t("settings.oauthSaveBtn")}
        </Button>
      </div>
    </div>
  );
}
