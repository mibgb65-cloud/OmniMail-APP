import { useI18n } from "../../../i18n";
import type { AppSettings } from "../../../types/settings";
import {
  headerFields,
  nameFields,
  type SharedField,
} from "../../ai/aiPrivacyScope";
import { Checkbox } from "../../common/Checkbox";
import { SwitchRow } from "../SwitchRow";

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
    <>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.aiConsentHeading")}
        </h3>
        <SwitchRow
          heading={t("settings.aiConfirmEachTimeTitle")}
          desc={t("settings.aiConfirmEachTimeDesc")}
          checked={settings.aiRequireConfirmEachTime}
          disabled={saving}
          onChange={(aiRequireConfirmEachTime) =>
            void onSave({ aiRequireConfirmEachTime })
          }
        />
      </div>
      <section
        className="settings-card ai-sharing"
        aria-label={t("settings.aiSharingTitle")}
      >
        <div className="settings-section-head">
          <h3 className="settings-section-title">
            {t("settings.aiSharingTitle")}
          </h3>
          <div className="settings-field-description text-xs">
            {t("settings.aiSharingHint")}
          </div>
        </div>
        <div className="ai-sharing-fields">
          <div role="group" aria-label={t("settings.aiSharingHeaders")}>
            <div className="settings-field-title">
              {t("settings.aiSharingHeaders")}
            </div>
            {headerFields.map(field)}
          </div>
          <div role="group" aria-label={t("settings.aiSharingNames")}>
            <div className="settings-field-title">
              {t("settings.aiSharingNames")}
            </div>
            {nameFields.map(field)}
          </div>
        </div>
        <div className="settings-field-description text-xs">
          {t("settings.aiSharingNameHint")} {t("settings.aiSharingScopeNote")}
        </div>
      </section>
    </>
  );
}
