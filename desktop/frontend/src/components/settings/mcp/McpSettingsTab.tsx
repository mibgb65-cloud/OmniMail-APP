import { useEffect } from "react";
import { useApp } from "../../../state/AppContext";
import { McpAuditLogCard } from "./McpAuditLogCard";
import { McpClientsCard } from "./McpClientsCard";
import { McpHeaderStatusBadge } from "./McpHeaderControls";
import { McpKeyModal } from "./McpKeyModal";
import { McpStatusCard } from "./McpStatusCard";

export { McpHeaderStatusBadge };

export function McpSettingsTab() {
  const { mcpStore } = useApp();
  useEffect(() => {
    void mcpStore.refreshAll();
  }, [mcpStore.refreshAll]);

  return (
    <div className="mcp-settings-stage">
      <McpStatusCard />
      <McpClientsCard />
      <McpAuditLogCard />
      <McpKeyModal />
    </div>
  );
}
