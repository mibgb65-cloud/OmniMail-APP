import { SettingDescription } from "./SettingDescription";
import { useTranslationSettings } from "../mail/translation/useTranslationSettings";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { CustomSelect, type CustomSelectOption } from "../common/CustomSelect";
import { useTranslation } from "../mail/translation/TranslationContext";
import {
  getLanguages,
  isLanguage,
} from "../mail/translation/translationLanguages";
import { getTranslationModes } from "../mail/translation/translationTypes";
import { SwitchRow } from "./SwitchRow";
import { TranslationEngineFields } from "./translation/TranslationEngineFields";

export function TranslationSettingsTab({ onOpenAi }: { onOpenAi: () => void }) {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const { preferences, savePreferences } = useTranslation();
  const { settings } = workspace;
  const { saving, save, error } = useTranslationSettings();

  const targetLanguageOptions: CustomSelectOption[] = Object.entries(
    getLanguages(lang),
  ).map(([code, name]) => ({
    value: code,
    label: `${name} (${code})`,
  }));

  const displayModeOptions: CustomSelectOption[] = getTranslationModes(t)
    .filter((m) => m.id !== "original")
    .map((m) =>
      m.id === "translated"
        ? {
            value: m.id,
            label: m.option,
            sublabel: t("settings.transModeInlineSub"),
            hint: t("settings.defaultHint"),
          }
        : {
            value: m.id,
            label: m.option,
            sublabel: t("settings.transModeBilingualSub"),
          },
    );

  return (
    <>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.transReadingHeading")}
        </h3>
        <SwitchRow
          heading={t("settings.transEnableTitle")}
          desc={t("settings.transEnableDesc")}
          checked={settings.translationEnabled}
          disabled={saving}
          onChange={(translationEnabled) => void save({ translationEnabled })}
        />
      </div>
      <div className="settings-stack" hidden={!settings.translationEnabled}>
        <TranslationEngineFields
          key={JSON.stringify([
            workspace.activeProfileId,
            settings.translationProvider,
            settings.translationEndpoint,
            settings.translationLibreEndpoint,
            settings.translationTimeoutSec,
          ])}
          settings={settings}
          saving={saving}
          save={save}
          onOpenAi={onOpenAi}
        >
          <div className="settings-row">
            <SettingDescription
              heading={t("settings.transDefaultTargetTitle")}
            />
            <CustomSelect
              ariaLabel={t("settings.transDefaultTargetTitle")}
              searchLabel={t("settings.transSearchLangLabel")}
              minMenuWidth={236}
              value={preferences.target}
              options={targetLanguageOptions}
              onChange={(value) => {
                if (isLanguage(value))
                  savePreferences({ ...preferences, target: value });
              }}
            />
          </div>
        </TranslationEngineFields>
        <div className="settings-card">
          <h3 className="settings-section-title">
            {t("settings.transLayoutBehaviorSection")}
          </h3>
          <div className="settings-row">
            <SettingDescription heading={t("settings.transDefaultModeTitle")} />
            <CustomSelect
              ariaLabel={t("settings.transDefaultModeTitle")}
              minMenuWidth={248}
              value={preferences.mode}
              options={displayModeOptions}
              onChange={(value) =>
                savePreferences({
                  ...preferences,
                  mode: value === "bilingual" ? "bilingual" : "translated",
                })
              }
            />
          </div>
          <SwitchRow
            heading={t("settings.transSyncSubjectTitle")}
            checked={preferences.includeSubject}
            onChange={(includeSubject) =>
              savePreferences({ ...preferences, includeSubject })
            }
          />
        </div>
      </div>
      {error && (
        <p className="settings-form-error" role="alert">
          {error}
        </p>
      )}
    </>
  );
}
