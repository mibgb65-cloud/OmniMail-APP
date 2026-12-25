import { useState } from "react";
import { useI18n } from "../../i18n";
import { profileApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { AppSettings } from "../../types/settings";
import type { AiSettingsSection } from "../../types/ui";
import { SettingsSection } from "./SettingsGroup";
import { Badge } from "../ui/badge";
import { SwitchRow } from "./SwitchRow";
import { SettingsSections } from "./SettingsSections";
import { AiSharingSettings } from "./ai/AiSharingSettings";
import { AiPersonalMemory } from "./ai/AiPersonalMemory";
import { AiProviderCard } from "./ai/AiProviderCard";
import { resolveAiProvider } from "./ai/providerOptions";
import { LocalAgentEnginesCard } from "./ai/LocalAgentEnginesCard";
import { OtpExtractCard } from "./ai/OtpExtractCard";
import "./ai/ai-settings.css";

const aiTabs = [
  { id: "model", title: "settings.aiByokSection" },
  { id: "memory", title: "settings.aiMemoryTab" },
  { id: "sharing", title: "settings.aiPrivacyTab" },
  { id: "agents", title: "settings.aiAgentsTab" },
  { id: "otp", title: "settings.otpGroup" },
] as const;

export function AiSettingsModeBadge() {
  const {
    workspace: { settings: s },
  } = useApp();
  const { t } = useI18n();
  if (!s.aiEnabled) return <Badge>{t("settings.aiModeDisabled")}</Badge>;
  const { mode } = resolveAiProvider(s.aiProvider, t);
  const ready =
    s.aiModel &&
    (mode === "preset" ? s.aiApiKeyMasked : mode === "ollama" || s.aiBaseUrl);
  if (!ready)
    return <Badge variant="accent">{t("settings.aiSetupNeeded")}</Badge>;
  return s.aiAutoSummarizeOnOpen ? (
    <Badge variant="ai">{t("settings.aiModeAutoSummarize")}</Badge>
  ) : (
    <Badge>{t("settings.aiModeOnDemand")}</Badge>
  );
}

export function AiSettingsTab({
  section,
  onSectionChange,
}: {
  section: AiSettingsSection;
  onSectionChange: (section: AiSettingsSection) => void;
}) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const s = workspace.settings;
  const [saving, setSaving] = useState(false);

  const save = async (patch: Partial<AppSettings>) => {
    const profileId = workspace.activeProfileId;
    setSaving(true);
    try {
      // 后端确认保存后再改变提示，避免开关与真正发送范围不一致。
      await profileApi.updateAppSettings(profileId, patch);
      workspace.applySettingsFromBackend(patch, profileId);
    } catch {
      toastStore.pushToast({
        tone: "warning",
        title: t("settings.aiSavePrivacyFailed"),
      });
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="ai-settings">
      <SettingsSections
        tabs={aiTabs}
        label={t("settings.navAi")}
        active={section}
        onSelect={onSectionChange}
        pages={{
          model: (
            <>
              <SettingsSection title={t("settings.aiMailHeading")}>
                <SwitchRow
                  heading={t("settings.aiEnableTitle")}
                  desc={t("settings.aiEnableDesc")}
                  checked={s.aiEnabled}
                  disabled={saving}
                  onChange={(aiEnabled) => void save({ aiEnabled })}
                />
                {s.aiEnabled && (
                  <div className="settings-dependent">
                    <SwitchRow
                      heading={t("settings.aiAutoSummarizeTitle")}
                      desc={t("settings.aiAutoSummarizeDesc")}
                      checked={s.aiAutoSummarizeOnOpen}
                      disabled={saving}
                      onChange={(aiAutoSummarizeOnOpen) =>
                        void save({ aiAutoSummarizeOnOpen })
                      }
                    />
                  </div>
                )}
              </SettingsSection>
              <AiProviderCard />
            </>
          ),
          memory: (
            <>
              <AiPersonalMemory key={workspace.activeProfileId} />
              <SettingsSection title={t("settings.historyHeading")}>
                <SwitchRow
                  heading={t("omni.history")}
                  desc={t("omni.historyHelp")}
                  checked={s.omniMemory !== false}
                  disabled={saving}
                  onChange={(omniMemory) => void save({ omniMemory })}
                />
                <SwitchRow
                  heading={t("settings.aiShareChatHistory")}
                  desc={[
                    t("settings.aiSharingHistoryHint"),
                    t("settings.aiHistoryCost"),
                  ].join(" ")}
                  checked={s.aiIncludeChatHistory}
                  disabled={saving}
                  onChange={(aiIncludeChatHistory) =>
                    void save({ aiIncludeChatHistory })
                  }
                />
              </SettingsSection>
            </>
          ),
          sharing: (
            <AiSharingSettings settings={s} saving={saving} onSave={save} />
          ),
          agents: <LocalAgentEnginesCard />,
          otp: <OtpExtractCard />,
        }}
      />
    </div>
  );
}
