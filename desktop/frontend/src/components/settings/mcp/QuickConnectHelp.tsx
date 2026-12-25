import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import { SettingDescription } from "../SettingDescription";
import type { McpSettingsSection } from "../settingsTopics";

export function QuickConnectHelp({
  onNavigate,
}: {
  onNavigate?: (id: McpSettingsSection) => void;
}) {
  const { t } = useI18n();
  const { mcpStore } = useApp();
  return (
    <section className="settings-card">
      <div className="settings-row settings-section-head">
        <SettingDescription
          section
          heading={t("mcp.otherSetup")}
          desc={t("mcp.keyHelp")}
        />
        <div className="settings-actions">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => mcpStore.setKeyModalMode({ open: true })}
          >
            {t("codexUi.createMcpKey")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            onClick={() =>
              mcpStore.setKeyModalMode({ open: true, transport: "api" })
            }
          >
            {t("codexUi.createApiKey")}
          </Button>
        </div>
      </div>
      <div className="settings-row">
        <span className="text-xs text-muted">{t("mcp.privacyNote")}</span>
        {onNavigate && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onNavigate("service")}
          >
            {t("mcp.manageService")}
          </Button>
        )}
      </div>
    </section>
  );
}
