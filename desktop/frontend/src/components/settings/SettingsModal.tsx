import { DialogOverlay, DialogContent } from "../ui/dialog";
import { SettingsPage } from "./SettingsPage";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { SettingsTabId } from "../../types/settings";
import { AccountsTab } from "./AccountsTab";
import { AiSettingsModeBadge, AiSettingsTab } from "./AiSettingsTab";
import { AutoReplyTab } from "./AutoReplyTab";
import { AutomationTab } from "./automation/AutomationTab";
import { ComposeTab } from "./ComposeTab";
import { GeneralTab } from "./GeneralTab";
import { PrivacyTab } from "./PrivacyTab";
import { RulesTab } from "./RulesTab";
import { SettingsSidebarNav } from "./SettingsSidebarNav";
import { AboutTab, ShortcutsTab } from "./ShortcutsAndAboutTabs";
import { StorageTab } from "./StorageTab";
import { SyncTab } from "./SyncTab";
import { TranslationSettingsTab } from "./TranslationSettingsTab";
import { McpHeaderStatusBadge, McpSettingsTab } from "./mcp/McpSettingsTab";
import { getSettingsNav } from "./settingsNav";

export function SettingsModal({
  initialTab,
  initialAccountId,
  automationSender,
  automationHistory,
  focusProxy,
}: {
  initialTab: SettingsTabId;
  initialAccountId?: string;
  automationSender?: string;
  automationHistory?: boolean;
  focusProxy?: boolean;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [tab, setTab] = useState<SettingsTabId>(
    initialTab === "account-detail" ? "accounts" : initialTab,
  );
  const [accountId, setAccountId] = useState<string | undefined>(
    initialAccountId,
  );
  const [aiTarget, setAiTarget] = useState<"otp" | "model">();
  const [sender, setSender] = useState(automationSender);
  const [query, setQuery] = useState("");
  const navItems = getSettingsNav(t);
  const visibleTabs = navItems.filter((item) =>
    [item.label, ...(item.keywords ?? [])].some((label) =>
      label.toLowerCase().includes(query.trim().toLowerCase()),
    ),
  );
  const activeMeta = navItems.find((item) => item.id === tab) ?? navItems[0];

  const accountSelected =
    tab === "accounts" &&
    workspace.accounts.some((account) => account.id === accountId);

  const renderTabBody = () => {
    switch (tab) {
      case "general":
        return <GeneralTab />;
      case "accounts":
      case "account-detail":
        return (
          <AccountsTab
            selectedAccountId={accountSelected ? accountId : undefined}
            focusProxy={focusProxy}
            onSelectAccount={setAccountId}
          />
        );
      case "sync":
        return <SyncTab focusProxy={focusProxy} />;
      case "compose":
        return <ComposeTab />;
      case "rules":
        return <RulesTab />;
      case "auto-reply":
        return <AutoReplyTab />;
      case "ai":
        return <AiSettingsTab initialSection={aiTarget} />;
      case "translation":
        return (
          <TranslationSettingsTab
            onOpenAi={() => {
              setAiTarget("model");
              setTab("ai");
            }}
          />
        );
      case "mcp":
        return <McpSettingsTab />;
      case "privacy":
        return (
          <PrivacyTab
            openOtp={() => {
              setAiTarget("otp");
              setTab("ai");
              requestAnimationFrame(() =>
                document
                  .getElementById("otp-settings")
                  ?.scrollIntoView({ block: "start" }),
              );
            }}
          />
        );
      case "storage":
        return <StorageTab />;
      case "shortcuts":
        return <ShortcutsTab />;
      case "about":
        return <AboutTab />;
    }
  };

  return (
    <DialogOverlay onDismiss={() => workspace.setOverlay({ type: "none" })}>
      <DialogContent
        className="settings-shell"
        aria-label={t("settings.modalAria")}
      >
        <SettingsSidebarNav
          tab={tab}
          query={query}
          visibleTabs={visibleTabs}
          onQueryChange={setQuery}
          onSelectTab={(nextTab) => {
            setSender(undefined);
            setAiTarget(undefined);
            setTab(nextTab);
            if (nextTab !== "accounts") setAccountId(undefined);
          }}
        />

        {tab === "automation" ? (
          <AutomationTab
            key={workspace.activeProfileId}
            sender={sender}
            initialHistory={automationHistory}
            accountId={initialAccountId}
            onConnect={() => {
              setSender(undefined);
              setTab("mcp");
            }}
          />
        ) : (
          <SettingsPage
            key={accountSelected ? `account-${accountId}` : tab}
            title={activeMeta.label}
            onBack={accountSelected ? () => setAccountId(undefined) : undefined}
            backLabel={t("settings.backToAccountsList")}
            badge={
              tab === "ai" ? (
                <AiSettingsModeBadge />
              ) : tab === "mcp" ? (
                <McpHeaderStatusBadge />
              ) : undefined
            }
          >
            {renderTabBody()}
          </SettingsPage>
        )}
      </DialogContent>
    </DialogOverlay>
  );
}
