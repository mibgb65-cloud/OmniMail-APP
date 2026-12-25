import { DialogOverlay, DialogContent } from "../ui/dialog";
import { SettingsPage } from "./SettingsPage";
import { useState } from "react";
import { useSettingsFocus } from "./useSettingsFocus";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { SettingsTabId } from "../../types/settings";
import type { AiSettingsSection } from "../../types/ui";
import { AccountsTab } from "./AccountsTab";
import { AiSettingsModeBadge, AiSettingsTab } from "./AiSettingsTab";
import { AutoReplyTab } from "./AutoReplyTab";
import { AutomationTab } from "./automation/AutomationTab";
import { ComposeTab } from "./ComposeTab";
import { ReadingTab } from "./ReadingTab";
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
import {
  aiTopics,
  mcpTopics,
  findSection,
  type McpSettingsSection,
} from "./settingsTopics";

export function SettingsModal({
  initialTab,
  initialAiSection,
  initialMcpSection,
  initialAccountId,
  automationSender,
  automationSeed,
  automationHistory,
  focusProxy,
}: {
  initialTab: SettingsTabId;
  initialAiSection?: AiSettingsSection;
  initialMcpSection?: McpSettingsSection;
  initialAccountId?: string;
  automationSender?: string;
  automationSeed?: import("./automation/workflow").Seed;
  automationHistory?: boolean;
  focusProxy?: boolean;
}) {
  const dialog = useSettingsFocus();
  const { workspace } = useApp();
  const { t } = useI18n();
  const [tab, setTab] = useState<SettingsTabId>(
    initialTab === "account-detail" ? "accounts" : initialTab,
  );
  const [accountId, setAccountId] = useState(initialAccountId);
  const [aiTarget, setAiTarget] = useState<AiSettingsSection>(
    initialAiSection ?? "model",
  );
  const [mcpTarget, setMcpTarget] = useState<McpSettingsSection>(
    initialMcpSection ?? "keys",
  );
  const [seed, setSeed] = useState(automationSeed);
  const [sender, setSender] = useState(automationSender);
  const [query, setQuery] = useState("");
  const navItems = getSettingsNav(t);
  const visibleTabs = navItems.filter((item) =>
    [item.label, item.group ?? "", ...(item.keywords ?? [])].some((label) =>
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
      case "reading":
        return <ReadingTab />;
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
        return <RulesTab query={query} />;
      case "auto-reply":
        return <AutoReplyTab />;
      case "ai":
        return (
          <AiSettingsTab
            key={workspace.activeProfileId}
            section={aiTarget}
            onSectionChange={setAiTarget}
          />
        );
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
        return (
          <McpSettingsTab
            key={workspace.activeProfileId}
            section={mcpTarget}
            onSectionChange={setMcpTarget}
          />
        );
      case "privacy":
        return (
          <PrivacyTab
            openOtp={() => {
              setAiTarget("otp");
              setTab("ai");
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
        ref={dialog}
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
            setSeed(undefined);
            if (nextTab === "ai") setAiTarget(findSection(query, aiTopics(t)));
            if (nextTab === "mcp")
              setMcpTarget(findSection(query, mcpTopics(t)));
            setTab(nextTab);
            if (nextTab !== "accounts") setAccountId(undefined);
          }}
        />
        {tab === "automation" ? (
          <AutomationTab
            key={workspace.activeProfileId}
            seed={seed}
            sender={sender}
            initialHistory={automationHistory}
            accountId={initialAccountId}
            onConnect={() => {
              setSender(undefined);
              setSeed(undefined);
              setMcpTarget("connect");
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
              tab === "ai" && aiTarget === "model" ? (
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
