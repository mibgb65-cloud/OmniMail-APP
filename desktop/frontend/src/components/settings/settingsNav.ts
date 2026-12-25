import type { IconName } from "../common/Icon";
import { t as globalT, type TranslationKey } from "../../i18n";
import type { SettingsTabId } from "../../types/settings";
import { aiTopics, mcpTopics } from "./settingsTopics";

export interface SettingsNavItem {
  id: SettingsTabId;
  label: string;
  icon: IconName;
  group?: string;
  keywords?: string[];
}

export function getSettingsNav(
  translate: (key: TranslationKey) => string = globalT,
): SettingsNavItem[] {
  const app = translate("settings.appCategory");
  const mail = translate("settings.mailCategory");
  const integrations = translate("settings.integrationsCategory");
  const data = translate("settings.dataCategory");
  return [
    {
      id: "general",
      icon: "sliders",
      group: app,
      label: translate("settings.navGeneral"),
      keywords: [
        translate("settings.languageTitle"),
        translate("settings.themeTitle"),
        translate("settings.cornerRadius"),
        translate("settings.desktopIntegrationSection"),
        translate("settings.launchAtStartupTitle"),
        translate("settings.closeToTrayTitle"),
        translate("settings.desktopNotifyTitle"),
        translate("settings.trayAndOnboardingTitle"),
        "中文",
        "English",
        "Language",
        "Theme",
        "Dark",
        "Light",
        "浅色",
        "深色",
      ],
    },
    {
      id: "accounts",
      icon: "mail",
      group: app,
      label: translate("settings.navAccounts"),
      keywords: [
        translate("settings.senderDisplayName"),
        translate("settings.oauthByoTitle"),
        "OAuth",
      ],
    },
    {
      id: "sync",
      icon: "refresh",
      group: app,
      label: translate("settings.navSync"),
      keywords: [
        translate("settings.proxyGroup"),
        translate("settings.historyGroup"),
        translate("settings.syncDiagHeading"),
        translate("settings.offlineWindowTitle"),
        "proxy",
        "代理",
      ],
    },
    {
      id: "shortcuts",
      icon: "keyboard",
      group: app,
      label: translate("settings.navShortcuts"),
    },
    {
      id: "reading",
      icon: "inbox",
      group: mail,
      label: translate("settings.appearanceSection"),
      keywords: [
        translate("chat.defaultViewTitle"),
        translate("chat.defaultViewChat"),
        translate("settings.spamTrashPosition"),
        translate("settings.threadOrder"),
        translate("settings.newestFirst"),
        translate("settings.oldestFirst"),
        translate("settings.belowArchive"),
        translate("settings.sidebarBottom"),
        translate("settings.densityTitle"),
        translate("settings.mailListStyleTitle"),
        translate("settings.mailListStyleCard"),
        translate("settings.mailListStyleDivider"),
        translate("settings.darkHtmlModeTitle"),
      ],
    },
    {
      id: "compose",
      icon: "pencil",
      group: mail,
      label: translate("settings.navCompose"),
      keywords: [
        translate("settings.composeDisplayMode"),
        translate("settings.composeDisplayPane"),
        translate("settings.composeDisplayPopup"),
        translate("settings.undoWindowTitle"),
        translate("settings.defaultSendAccountTitle"),
      ],
    },
    {
      id: "translation",
      icon: "language",
      group: mail,
      label: translate("settings.navTranslation"),
    },
    {
      id: "auto-reply",
      icon: "autoReply",
      group: mail,
      label: translate("settings.navAutoReply"),
    },
    {
      id: "rules",
      icon: "rule",
      group: mail,
      label: translate("settings.navRules"),
      keywords: [
        translate("mailWorkflow.filing"),
        translate("folders.senderGroups"),
        translate("folders.groupSender"),
      ],
    },
    {
      id: "ai",
      icon: "omniAi",
      group: integrations,
      label: translate("settings.navAi"),
      keywords: Object.values(aiTopics(translate)).flat(),
    },
    {
      id: "automation",
      icon: "zap",
      group: integrations,
      label: translate("automation.title"),
      keywords: [
        "定时",
        "任务",
        "发件人",
        "触发条件",
        "ChatGPT",
        "Codex",
        "trigger",
        "schedule",
        "tasks",
      ],
    },
    {
      id: "mcp",
      icon: "plug",
      group: integrations,
      label: translate("settings.navMcp"),
      keywords: Object.values(mcpTopics(translate)).flat(),
    },
    {
      id: "privacy",
      icon: "shield",
      group: data,
      label: translate("settings.navPrivacy"),
      keywords: [
        translate("settings.privacyBlockRemoteTitle"),
        translate("settings.privacyPhishingTitle"),
        translate("settings.privacyWipeTitle"),
      ],
    },
    {
      id: "storage",
      icon: "database",
      group: data,
      label: translate("settings.navStorage"),
      keywords: [
        translate("settings.storageBackupTitle"),
        translate("settings.storageQuotaTitle"),
        translate("mailImport.entryCardTitle"),
      ],
    },
    {
      id: "about",
      icon: "info",
      label: translate("settings.navAbout"),
      keywords: [
        translate("settings.footerAboutTitle"),
        translate("settings.aboutCheckUpdatesBtn"),
        "版本",
        "version",
      ],
    },
  ];
}
