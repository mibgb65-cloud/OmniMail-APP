import { TranslationChannelSelect } from "../../mail/translation/TranslationChannelSelect";
import { translationAiReady } from "../../mail/translation/translationChannels";
import { SettingsGroup } from "../SettingsGroup";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useState, type ReactNode } from "react";
import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { useI18n } from "../../../i18n";
import type { AppSettings } from "../../../types/settings";
import type { TranslationSettingsPatch } from "../../mail/translation/useTranslationSettings";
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
  const libre = settings.translationProvider === "libretranslate";
  const editable = libre || settings.translationProvider === "bilibili";
  const field = libre ? "translationLibreEndpoint" : "translationEndpoint";
  const [endpoint, setEndpoint] = useState(settings[field]);
  const [timeout, setTimeoutSec] = useState(
    String(settings.translationTimeoutSec),
  );
  const usesAI = settings.translationProvider === "ai";
  const dirty =
    endpoint.trim() !== settings[field] ||
    timeout !== String(settings.translationTimeoutSec);
  const seconds = Number(timeout);
  const canSave =
    endpoint.trim() &&
    Number.isInteger(seconds) &&
    seconds >= 1 &&
    seconds <= 30;
  const initial = INITIAL_SETTINGS[field];

  return (
    <section
      className="settings-card"
      aria-label={t("settings.transEngineSection")}
    >
      <h3 className="settings-section-title">
        {t("settings.transEngineSection")}
      </h3>
      <TranslationChannelSelect
        settings={settings}
        disabled={saving}
        onChange={(translationProvider) => void save({ translationProvider })}
      />
      {children}
      {usesAI ? (
        <div className="settings-row">
          <span className="text-sm text-muted">
            {translationAiReady(settings)
              ? t("settings.transAiByokSub")
              : t("settings.transNeedAiHint")}
          </span>
          <Button variant="secondary" size="sm" onClick={onOpenAi}>
            {t("settings.transConfigureModelBtn")}
          </Button>
        </div>
      ) : (
        <SettingsGroup
          title={t("settings.advancedConnection")}
          summary={dirty ? t("settings.unsavedSettings") : undefined}
        >
          <form
            className="translation-engine-form"
            onSubmit={(e) => {
              e.preventDefault();
              if (dirty && canSave && !saving)
                void save({
                  ...(editable ? { [field]: endpoint.trim() } : {}),
                  translationTimeoutSec: seconds,
                });
            }}
          >
            {editable && (
              <>
                <div className="settings-row">
                  <Label htmlFor="translation-endpoint">
                    {t("settings.transEndpointUrl")}
                  </Label>
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    disabled={
                      saving ||
                      (endpoint === initial && settings[field] === initial)
                    }
                    onClick={() => {
                      setEndpoint(initial);
                      if (settings[field] !== initial)
                        void save({ [field]: initial });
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
                  {t(
                    libre
                      ? "settings.transLibreHelp"
                      : "settings.transEndpointHelp",
                  )}
                </p>
              </>
            )}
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
          (usesAI ? !translationAiReady(settings) : dirty)
        }
      />
    </section>
  );
}
