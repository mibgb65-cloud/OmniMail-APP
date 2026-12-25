import { useEffect } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { SettingsSections } from "../SettingsSections";
import type { McpSettingsSection } from "../settingsTopics";
import { McpAuditLogCard } from "./McpAuditLogCard";
import { McpClientsCard } from "./McpClientsCard";
import { McpKeyModal } from "./McpKeyModal";
import { QuickConnect } from "./QuickConnect";
import { McpStatusCard } from "./McpStatusCard";
import { AccessDirectory } from "./catalog/AccessDirectory";
import { PermissionCatalog } from "./catalog/PermissionCatalog";

export { McpHeaderStatusBadge } from "./McpHeaderControls";

const tabs = [
  { id: "keys", title: "access.external" },
  { id: "connect", title: "codexUi.fast" },
  { id: "internal", title: "access.internal" },
  { id: "service", title: "mcp.serviceTab" },
  { id: "activity", title: "mcp.auditSectionTitle" },
] as const;

export function McpSettingsTab({
  section,
  onSectionChange,
}: {
  section: McpSettingsSection;
  onSectionChange: (id: McpSettingsSection) => void;
}) {
  const {
    workspace,
    mcpStore: { refreshAll },
  } = useApp();
  const { t } = useI18n();
  useEffect(() => {
    void refreshAll();
  }, [refreshAll]);
  return (
    <PermissionCatalog>
      <SettingsSections
        label={t("settings.navMcp")}
        tabs={tabs}
        active={section}
        onSelect={onSectionChange}
        pages={{
          connect: (
            <QuickConnect
              key={workspace.activeProfileId}
              onNavigate={onSectionChange}
            />
          ),
          keys: <McpClientsCard />,
          internal: <AccessDirectory />,
          service: <McpStatusCard />,
          activity: <McpAuditLogCard />,
        }}
      />
      <McpKeyModal />
    </PermissionCatalog>
  );
}
