import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { LanguageCode, ThemePreference } from "../../types/settings";
import { CustomSelect } from "../common/CustomSelect";

interface OnboardingInitCardProps {
  dataDir: string;
}

export function OnboardingInitCard({ dataDir }: OnboardingInitCardProps) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const s = workspace.settings;

  return (
    <>
      <div className="onboarding-ready-strip">
        <div className="onboarding-ready-main">
          <span className="onboarding-ready-dot" aria-hidden="true" />
          <div style={{ minWidth: 0 }}>
            <div className="onboarding-ready-title">
              {t("onboarding.installReadyTitle")}
            </div>
            <div className="onboarding-ready-path" title={dataDir}>
              {t("onboarding.installReadyPath", { dir: dataDir })}
            </div>
          </div>
        </div>
        <span className="onboarding-ready-badge">
          {t("onboarding.installReadyReadonlyBadge")}
        </span>
      </div>

      <div className="settings-card" style={{ gap: 10, padding: "12px 14px" }}>
        <div className="row-between" style={{ gap: 8 }}>
          <strong style={{ fontSize: 12.5 }}>
            {t("onboarding.appearanceLangTitle")}
          </strong>
          <span className="text-xs text-muted">
            {t("onboarding.appearanceLangHint")}
          </span>
        </div>

        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(2, minmax(0, 1fr))",
            gap: 8,
          }}
        >
          <CustomSelect
            compact
            fullWidth
            value={s.themePreference}
            ariaLabel={t("onboarding.initThemeAria")}
            options={[
              { value: "system", label: t("onboarding.themeSystemOpt") },
              { value: "light", label: t("onboarding.themeLightOpt") },
              { value: "dark", label: t("onboarding.themeDarkOpt") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({
                themePreference: val as ThemePreference,
              })
            }
          />
          <CustomSelect
            compact
            fullWidth
            value={s.language}
            ariaLabel={t("onboarding.initLangAria")}
            options={[
              { value: "zh-CN", label: t("onboarding.langZhOpt") },
              { value: "en-US", label: t("onboarding.langEnOpt") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({ language: val as LanguageCode })
            }
          />
        </div>
      </div>
    </>
  );
}
