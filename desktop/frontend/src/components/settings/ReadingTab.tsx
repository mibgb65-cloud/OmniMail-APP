import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { SettingsChoice } from "./SettingsChoice";
import { SettingsSection } from "./SettingsGroup";

export function ReadingTab() {
  const { workspace } = useApp();
  const { settings: s, updateSettings } = workspace;
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  return (
    <>
      <SettingsSection title={t("settings.inboxHeading")}>
        {chatView && (
          <SettingsChoice
            title={t("chat.defaultViewTitle")}
            value={chatView.defaultViewMode ?? "list"}
            choices={[
              {
                value: "list",
                label: t("chat.defaultViewList"),
              },
              {
                value: "chat",
                label: t("chat.defaultViewChat"),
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
          value={s.mailListStyle ?? "card"}
          choices={[
            { value: "card", label: t("settings.mailListStyleCard") },
            { value: "divider", label: t("settings.mailListStyleDivider") },
          ]}
          onChange={(mailListStyle) => updateSettings({ mailListStyle })}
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
      </SettingsSection>
      <SettingsSection title={t("settings.readingHeading")}>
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
          title={t("settings.darkHtmlModeTitle")}
          desc={t("settings.darkHtmlModeDesc")}
          value={s.darkHtmlMode ?? "adaptive"}
          choices={[
            { value: "adaptive", label: t("reader.htmlThemeAdaptive") },
            { value: "paper", label: t("reader.htmlThemePaper") },
          ]}
          onChange={(darkHtmlMode) => updateSettings({ darkHtmlMode })}
        />
      </SettingsSection>
    </>
  );
}
