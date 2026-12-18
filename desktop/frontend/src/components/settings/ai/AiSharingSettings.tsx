import { useI18n } from "../../../i18n";
import type { AppSettings } from "../../../types/settings";
import {
  headerFields,
  nameFields,
  type SharedField,
} from "../../ai/aiPrivacyScope";
import { Checkbox } from "../../common/Checkbox";
import { SettingDescription } from "../SettingDescription";
import { SwitchRow } from "../SwitchRow";
import "./ai-sharing.css";

export function AiSharingSettings({
  settings,
  saving,
  onSave,
}: {
  settings: AppSettings;
  saving: boolean;
  onSave: (patch: Partial<AppSettings>) => Promise<void>;
}) {
  const { t } = useI18n();
  const field = (key: SharedField) => {
    const name = `aiInclude${key}` as const;
    const label = t(`settings.aiShare${key}`);
    return (
      <Checkbox
        key={name}
        checked={settings[name]}
        ariaLabel={label}
        disabled={saving}
        onChange={(value) => void onSave({ [name]: value })}
      >
        {label}
      </Checkbox>
    );
  };
  return (
    <section
      className="settings-card"
      aria-label={t("settings.aiSharingTitle")}
    >
      <SettingDescription
        heading={t("settings.aiSharingTitle")}
        desc={t("settings.aiSharingHint")}
      />
      <div
        className="settings-checks"
        role="group"
        aria-label={t("settings.aiSharingNames")}
      >
        <span className="settings-field-title">
          {t("settings.aiSharingNames")}
        </span>
        {nameFields.map(field)}
      </div>
      <div
        className="settings-checks"
        role="group"
        aria-label={t("settings.aiSharingHeaders")}
      >
        <span className="settings-field-title">
          {t("settings.aiSharingHeaders")}
        </span>
        {headerFields.map(field)}
      </div>
      <SwitchRow
        heading={t("settings.aiShareChatHistory")}
        desc={t("settings.aiSharingHistoryHint")}
        checked={settings.aiIncludeChatHistory}
        disabled={saving}
        onChange={(aiIncludeChatHistory) =>
          void onSave({ aiIncludeChatHistory })
        }
      />
      <div className="ai-sharing-note">
        {t("settings.aiSharingNameHint")} {t("settings.aiSharingScopeNote")}
      </div>
    </section>
  );
}
