import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { SettingsChoice } from "./SettingsChoice";
import { SettingsSection } from "./SettingsGroup";

const languages = [
  { value: "zh-CN", lang: "zh-CN", label: "简体中文" },
  { value: "en-US", lang: "en-US", label: "English" },
] as const;

export function AppearanceCard() {
  const { workspace } = useApp();
  const { settings: s, updateSettings } = workspace;
  const { t } = useI18n();
  return (
    <SettingsSection title={t("settings.appearanceHeading")}>
      <SettingsChoice
        title={t("settings.languageTitle")}
        value={s.language}
        choices={languages}
        onChange={(language) => updateSettings({ language })}
      />
      <SettingsChoice
        title={t("settings.themeTitle")}
        value={s.themePreference}
        choices={[
          { value: "light", label: t("settings.themeLight") },
          { value: "dark", label: t("settings.themeDark") },
          { value: "system", label: t("settings.themeSystem") },
        ]}
        onChange={(themePreference) => updateSettings({ themePreference })}
      />
      <SettingsChoice
        title={t("settings.cornerRadius")}
        value={s.cornerRadius ?? "medium"}
        choices={[
          { value: "small", label: t("settings.radiusSmall") },
          { value: "medium", label: t("settings.radiusMedium") },
          { value: "large", label: t("settings.radiusLarge") },
        ]}
        onChange={(cornerRadius) => updateSettings({ cornerRadius })}
      />
    </SettingsSection>
  );
}
