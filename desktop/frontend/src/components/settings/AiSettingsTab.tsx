import { SettingsGroup } from "./SettingsGroup";
import { Badge } from "../ui/badge";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { profileApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { AppSettings } from "../../types/settings";
import { AiSharingSettings } from "./ai/AiSharingSettings";
import { AiProviderCard } from "./ai/AiProviderCard";
import { LocalAgentEnginesCard } from "./ai/LocalAgentEnginesCard";
import { OtpExtractCard } from "./ai/OtpExtractCard";
import { SwitchRow } from "./SwitchRow";

export function AiSettingsModeBadge() {
  const {
    workspace: { settings },
  } = useApp();
  const { t } = useI18n();
  const automatic = settings.aiEnabled && settings.aiAutoSummarizeOnOpen;
  return (
    <Badge variant={automatic ? "ai" : "default"}>
      {!settings.aiEnabled
        ? t("settings.aiModeDisabled")
        : automatic
          ? t("settings.aiModeAutoSummarize")
          : t("settings.aiModeOnDemand")}
    </Badge>
  );
}

export function AiSettingsTab({
  initialSection,
}: { initialSection?: "otp" | "model" } = {}) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const s = workspace.settings;
  const [saving, setSaving] = useState(false);

  const savePrivacy = async (patch: Partial<AppSettings>) => {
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
    <>
      <div className="settings-card">
        <SwitchRow
          heading={t("settings.aiEnableTitle")}
          desc={t("settings.aiEnableDesc")}
          checked={s.aiEnabled}
          disabled={saving}
          onChange={(v) => void savePrivacy({ aiEnabled: v })}
        />
        {s.aiEnabled && (
          <>
            <SwitchRow
              heading={t("settings.aiAutoSummarizeTitle")}
              desc={
                s.aiAutoSummarizeOnOpen
                  ? `${t("settings.aiAutoSummarizeDesc")} ${t("settings.aiAutoSummarizeFootnote")}`
                  : t("settings.aiAutoSummarizeDesc")
              }
              checked={s.aiAutoSummarizeOnOpen}
              disabled={saving || !s.aiEnabled}
              onChange={(v) => void savePrivacy({ aiAutoSummarizeOnOpen: v })}
            />
            <SwitchRow
              heading={t("settings.aiConfirmEachTimeTitle")}
              desc={t("settings.aiConfirmEachTimeDesc")}
              checked={s.aiRequireConfirmEachTime}
              disabled={saving}
              onChange={(v) =>
                void savePrivacy({ aiRequireConfirmEachTime: v })
              }
            />
          </>
        )}
      </div>
      <AiSharingSettings settings={s} saving={saving} onSave={savePrivacy} />
      <SettingsGroup
        title={t("settings.aiByokSection")}
        icon="sliders"
        defaultOpen={initialSection === "model"}
        summary={
          s.aiApiKeyMasked ||
          s.aiProvider === "ollama" ||
          s.aiProvider === "custom"
            ? s.aiModel
            : t("settings.aiBadgePendingKey")
        }
      >
        <AiProviderCard key={workspace.activeProfileId} />
      </SettingsGroup>
      <SettingsGroup title={t("settings.agentGroup")} icon="sparkle">
        <LocalAgentEnginesCard key={workspace.activeProfileId} />
      </SettingsGroup>
      <SettingsGroup
        title={t("settings.otpGroup")}
        icon="shield"
        defaultOpen={initialSection === "otp"}
        summary={t(
          s.otpExtractEnabled ? "settings.replyOn" : "settings.replyOff",
        )}
      >
        <OtpExtractCard key={workspace.activeProfileId} />
      </SettingsGroup>
    </>
  );
}
