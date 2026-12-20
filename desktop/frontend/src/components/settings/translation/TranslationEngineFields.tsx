import { SettingDescription } from "../SettingDescription";
import { SettingsGroup } from "../SettingsGroup";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useState, type ReactNode } from "react";
import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { useI18n } from "../../../i18n";
import type { AppSettings } from "../../../types/settings";
import {
  CustomSelect,
  type CustomSelectOption,
} from "../../common/CustomSelect";
import type { TranslationSettingsPatch } from "../TranslationSettingsTab";
import { TranslationConnectionTest } from "./TranslationConnectionTest";

export function TranslationEngineFields({
  settings,
  saving,
  save,
  onOpenAi,
  children,
}: {
  settings: AppSettings;
  saving: boolean;
  save: (patch: TranslationSettingsPatch) => Promise<void>;
  onOpenAi: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  const [endpoint, setEndpoint] = useState(settings.translationEndpoint);
  const [timeout, setTimeoutSec] = useState(
    String(settings.translationTimeoutSec),
  );
  const usesAI = settings.translationProvider === "ai";
  const dirty =
    endpoint.trim() !== settings.translationEndpoint ||
    timeout !== String(settings.translationTimeoutSec);
  const seconds = Number(timeout);
  const canSave =
    endpoint.trim() &&
    Number.isInteger(seconds) &&
    seconds >= 1 &&
    seconds <= 30;
  const initial = INITIAL_SETTINGS.translationEndpoint;

  const providerOptions: CustomSelectOption[] = [
    {
      value: "bilibili",
      label: t("settings.transBilibiliFreeOption"),
      sublabel: t("settings.transNoApiKeySub"),
      hint: t("settings.recommendedHint"),
    },
    {
      value: "ai",
      label: t("settings.transAiByokOption"),
      sublabel: t("settings.transAiByokSub"),
      hint: "BYOK",
    },
  ];

  return (
    <section
      className="settings-card"
      aria-label={t("settings.transEngineSection")}
    >
      <div className="settings-row">
        <SettingDescription heading={t("settings.transProviderTitle")} />
        <CustomSelect
          ariaLabel={t("settings.transProviderTitle")}
          disabled={saving}
          minMenuWidth={252}
          value={settings.translationProvider}
          options={providerOptions}
          onChange={(value) => {
            if (value === "ai" || value === "bilibili")
              void save({ translationProvider: value });
          }}
        />
      </div>
      {children}
      {usesAI ? (
        <div className="settings-row">
          <span className="text-sm text-muted">
            {settings.aiEnabled
              ? t("settings.transUsingAiHint")
              : t("settings.transNeedAiHint")}
          </span>
          <Button variant="secondary" size="sm" onClick={onOpenAi}>
            {t("settings.transConfigureModelBtn")}
          </Button>
        </div>
      ) : (
        <SettingsGroup
          title={t("settings.advancedConnection")}
          icon="sliders"
          summary={dirty ? t("settings.unsavedSettings") : undefined}
        >
          <form
            className="translation-engine-form"
            onSubmit={(e) => {
              e.preventDefault();
              if (dirty && canSave && !saving)
                void save({
                  translationEndpoint: endpoint.trim(),
                  translationTimeoutSec: seconds,
                });
            }}
          >
            <div className="settings-row">
              <Label htmlFor="translation-endpoint">
                {t("settings.transEndpointUrl")}
              </Label>
              <Button
                variant="secondary"
                size="sm"
                disabled={
                  saving ||
                  (endpoint === initial &&
                    settings.translationEndpoint === initial)
                }
                onClick={() => {
                  setEndpoint(initial);
                  if (settings.translationEndpoint !== initial)
                    void save({ translationEndpoint: initial });
                }}
              >
                {t("settings.transResetDefaultEndpoint")}
              </Button>
            </div>
            <Input
              id="translation-endpoint"
              type="url"
              value={endpoint}
              placeholder={initial}
              maxLength={2048}
              required
              disabled={saving}
              onChange={(e) => setEndpoint(e.target.value)}
            />
            <p className="text-xs text-muted translation-setting-note">
              {t("settings.transEndpointHelp")}
            </p>
            <Label className="settings-row">
              <span>{t("settings.transTimeoutLabel")}</span>
              <span className="row">
                <Input
                  className="translation-timeout-input"
                  type="number"
                  min={1}
                  max={30}
                  step={1}
                  required
                  aria-label={t("settings.transTimeoutAria")}
                  value={timeout}
                  placeholder={String(INITIAL_SETTINGS.translationTimeoutSec)}
                  disabled={saving}
                  onChange={(e) => setTimeoutSec(e.target.value)}
                />
                <span className="text-xs text-muted">
                  {t("settings.transTimeoutSuffix")}
                </span>
              </span>
            </Label>
            <Button
              size="sm"
              type="submit"
              className="translation-engine-save"
              disabled={!dirty || !canSave || saving}
            >
              {t("settings.transSaveEngineBtn")}
            </Button>
          </form>
        </SettingsGroup>
      )}
      <TranslationConnectionTest
        key={`${settings.translationEnabled}|${settings.aiEnabled}|${settings.aiProvider}|${settings.aiModel}|${settings.aiBaseUrl}`}
        disabled={
          saving ||
          !settings.translationEnabled ||
          (usesAI ? !settings.aiEnabled : dirty)
        }
      />
    </section>
  );
}
