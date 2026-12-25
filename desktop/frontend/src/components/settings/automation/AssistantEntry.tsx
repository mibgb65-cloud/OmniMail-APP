import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import { SettingDescription } from "../SettingDescription";

export function AssistantEntry() {
  const { t } = useI18n();
  const { workspace, aiStore } = useApp();
  return (
    <div className="settings-row">
      <SettingDescription
        heading={t("automation.assistant")}
        desc={t("automation.assistantNote")}
      />
      <Button
        size="sm"
        variant="secondary"
        onClick={() => {
          workspace.setOverlay({ type: "none" });
          aiStore.setAiOpen(true);
        }}
      >
        {t("automation.openAssistant")}
      </Button>
    </div>
  );
}
