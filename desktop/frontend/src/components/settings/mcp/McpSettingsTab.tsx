import { McpAuditLogCard } from "./McpAuditLogCard";
import { McpClientsCard } from "./McpClientsCard";
import { McpHeaderActions, McpHeaderStatusBadge } from "./McpHeaderControls";
import { McpKeyModal } from "./McpKeyModal";
import { McpStatusCard } from "./McpStatusCard";

export { McpHeaderActions, McpHeaderStatusBadge };

export function McpSettingsTab() {
  return (
    <div className="mcp-settings-stage">
      <McpStatusCard />
      <McpClientsCard />
      <McpAuditLogCard />
      <McpKeyModal />
    </div>
  );
}
