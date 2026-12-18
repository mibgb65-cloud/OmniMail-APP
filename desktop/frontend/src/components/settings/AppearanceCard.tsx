import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { SettingsChoice } from "./SettingsChoice";
import { SettingsGroup } from "./SettingsGroup";

const languages = [
  { value: "zh-CN", lang: "zh-CN", label: "简体中文" },
  { value: "en-US", lang: "en-US", label: "English" },
] as const;

export function AppearanceCard() {
  const { workspace } = useApp();
  const { settings: s, updateSettings } = workspace;
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const style = s.mailListStyle ?? "card";
  const styleLabel = t(
    style === "card"
      ? "settings.mailListStyleCard"
      : "settings.mailListStyleDivider",
  );
  const densityLabel = t(
    s.density === "compact"
      ? "settings.densityCompact"
      : "settings.densityComfortable",
  );
  return (
    <>
      <div className="settings-card">
        <SettingsChoice
          title={t("settings.languageTitle")}
          value={s.language}
          choices={languages}
          onChange={(language) => updateSettings({ language })}
        />
        <SettingsChoice
          title={t("settings.themeTitle")}
          className="settings-theme-options"
          value={s.themePreference}
          choices={[
            { value: "light", icon: "sun", label: t("settings.themeLight") },
            { value: "dark", icon: "moon", label: t("settings.themeDark") },
            {
              value: "system",
              icon: "sliders",
              label: t("settings.themeSystem"),
            },
          ]}
          onChange={(themePreference) => updateSettings({ themePreference })}
        />
        <SettingsChoice
          title={t("settings.cornerRadius")}
          className="settings-radius-options"
          value={s.cornerRadius ?? "medium"}
          choices={[
            { value: "small", label: t("settings.radiusSmall") },
            { value: "medium", label: t("settings.radiusMedium") },
            { value: "large", label: t("settings.radiusLarge") },
          ]}
          onChange={(cornerRadius) => updateSettings({ cornerRadius })}
        />
      </div>
      <SettingsGroup
        title={t("settings.appearanceSection")}
        icon="listBullet"
        summary={[styleLabel, densityLabel].join(" · ")}
      >
        {chatView && (
          <SettingsChoice
            title={t("chat.defaultViewTitle")}
            value={chatView.defaultViewMode ?? "list"}
            choices={[
              {
                value: "list",
                label: t("chat.defaultViewList"),
                icon: "listBullet",
              },
              {
                value: "chat",
                label: t("chat.defaultViewChat"),
                icon: "chatBubble",
              },
            ]}
            onChange={chatView.setDefaultViewMode}
          />
        )}
        <SettingsChoice
          title={t("settings.spamTrashPosition")}
          value={s.spamTrashPosition ?? "archive"}
          choices={[
            { value: "archive", label: t("settings.belowArchive") },
            { value: "bottom", label: t("settings.sidebarBottom") },
          ]}
          onChange={(spamTrashPosition) =>
            updateSettings({ spamTrashPosition })
          }
        />
        <SettingsChoice
          title={t("settings.mailListStyleTitle")}
          value={style}
          choices={[
            { value: "card", label: t("settings.mailListStyleCard") },
            { value: "divider", label: t("settings.mailListStyleDivider") },
          ]}
          onChange={(mailListStyle) => updateSettings({ mailListStyle })}
        />
        <SettingsChoice
          title={t("settings.threadOrder")}
          value={s.threadOrder ?? "desc"}
          choices={[
            { value: "desc", label: t("settings.newestFirst") },
            { value: "asc", label: t("settings.oldestFirst") },
          ]}
          onChange={(threadOrder) => updateSettings({ threadOrder })}
        />
        <SettingsChoice
          title={t("settings.densityTitle")}
          desc={t("settings.densityDesc")}
          value={s.density}
          choices={[
            { value: "comfortable", label: t("settings.densityComfortable") },
            { value: "compact", label: t("settings.densityCompact") },
          ]}
          onChange={(density) => updateSettings({ density })}
        />
        <SettingsChoice
          title={t("settings.darkHtmlModeTitle")}
          desc={t("settings.darkHtmlModeDesc")}
          value={s.darkHtmlMode ?? "adaptive"}
          choices={[
            { value: "adaptive", label: t("reader.htmlThemeAdaptive") },
            { value: "paper", label: t("reader.htmlThemePaper") },
          ]}
          onChange={(darkHtmlMode) => updateSettings({ darkHtmlMode })}
        />
      </SettingsGroup>
    </>
  );
}
