import { useI18n, type TranslationKey } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { LanguageCode, ThemePreference } from "../../types/settings";
import { ThemePreviewArt } from "./ThemePreviewArt";
import { Button } from "../ui/button";

const THEME_OPTIONS: ReadonlyArray<{
  value: ThemePreference;
  labelKey: TranslationKey;
}> = [
  { value: "light", labelKey: "onboarding.themeLight" },
  { value: "dark", labelKey: "onboarding.themeDark" },
  { value: "system", labelKey: "onboarding.themeSystem" },
];

const LANGUAGE_OPTIONS: ReadonlyArray<{
  value: LanguageCode;
  label: string;
}> = [
  { value: "zh-CN", label: "简体中文" },
  { value: "en-US", label: "English" },
];

export function OnboardingAppearancePicker() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const { themePreference, language } = workspace.settings;

  return (
    <div className="ob-prefs">
      <div className="ob-section">
        <span className="ob-section-label">
          {t("onboarding.appearanceLabel")}
        </span>
        <div
          className="ob-theme-grid"
          role="radiogroup"
          aria-label={t("onboarding.initThemeAria")}
        >
          {THEME_OPTIONS.map((opt) => {
            const active = themePreference === opt.value;
            return (
              <Button
                key={opt.value}
                variant="plain"
                role="radio"
                aria-checked={active}
                className={`ob-theme-card${active ? " is-active" : ""}`}
                onClick={() =>
                  workspace.updateSettings({ themePreference: opt.value })
                }
              >
                <ThemePreviewArt theme={opt.value} active={active} />
                <span className="ob-theme-name">{t(opt.labelKey)}</span>
              </Button>
            );
          })}
        </div>
      </div>

      <div className="ob-lang-row">
        <span className="ob-section-label">
          {t("onboarding.languageLabel")}
        </span>
        <div
          className="ob-lang-segment"
          role="radiogroup"
          aria-label={t("onboarding.initLangAria")}
        >
          {LANGUAGE_OPTIONS.map((opt) => {
            const active = language === opt.value;
            return (
              <Button
                key={opt.value}
                variant="plain"
                role="radio"
                aria-checked={active}
                lang={opt.value}
                className={`ob-lang-btn${active ? " is-active" : ""}`}
                onClick={() =>
                  workspace.updateSettings({ language: opt.value })
                }
              >
                {opt.label}
              </Button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
