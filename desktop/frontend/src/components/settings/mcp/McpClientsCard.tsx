import { McpClientDetails } from "./McpClientDetails";
import { GrantedAccess } from "./catalog/GrantedAccess";
import { ConnectionActions } from "./LocalConnectionActions";
import { Button } from "../../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey } from "../../../types/mcp";

export function McpClientsCard() {
  const { mcpStore } = useApp();
  const { t } = useI18n();
  const [confirmRevokeId, setConfirmRevokeId] = useState<string | null>(null);
  const [revoking, setRevoking] = useState(false);
  const revoke = async (key: McpClientKey) => {
    setRevoking(true);
    try {
      await mcpStore.revokeKey(key);
      setConfirmRevokeId(null);
    } catch (error) {
      await mcpStore.toastErr(error);
    } finally {
      setRevoking(false);
    }
  };
  const [nowMs, setNowMs] = useState(() => Date.now());
  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 30_000);
    return () => window.clearInterval(id);
  }, []);
  return (
    <div className="settings-card mcp-clients-card">
      <div className="settings-row settings-section-head">
        <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
          <h3 className="settings-section-title">
            {t("mcp.clientsSectionTitle")}
          </h3>
          {mcpStore.keys.length > 0 && (
            <span className="mcp-mono-pill">{mcpStore.keys.length}</span>
          )}
        </div>
        <Button
          size="sm"
          onClick={() => mcpStore.setKeyModalMode({ open: true })}
        >
          {t("mcp.newKeyPrimaryBtn")}
        </Button>
      </div>

      {!mcpStore.status.running && mcpStore.keys.length > 0 && (
        <span className="access-note">{t("access.externalPaused")}</span>
      )}
      {mcpStore.keys.length === 0 ? (
        <div className="mcp-empty-box">{t("mcp.emptyClientsHint")}</div>
      ) : (
        <div className="mcp-client-list">
          {mcpStore.keys.map((k) => {
            const confirming = confirmRevokeId === k.id;
            return (
              <div key={k.id} className="mcp-client-row">
                <McpClientDetails client={k} nowMs={nowMs} />
                <div className="mcp-client-actions">
                  {!confirming && (
                    <>
                      <ConnectionActions client={k} />
                      <Button
                        variant="plain"
                        className="mcp-row-btn"
                        onClick={() =>
                          mcpStore.setKeyModalMode({ open: true, editing: k })
                        }
                      >
                        {t("mcp.editKeyBtn")}
                      </Button>
                    </>
                  )}
                  {confirming ? (
                    <>
                      <span className="text-xs text-muted" role="status">
                        {t("mcp.revokeHint")}
                      </span>
                      <Button
                        variant="plain"
                        disabled={revoking}
                        className="mcp-row-btn is-danger"
                        onClick={() => void revoke(k)}
                      >
                        {t("mcp.confirmRevokeBtn")}
                      </Button>
                      <Button
                        variant="plain"
                        className="mcp-row-btn"
                        disabled={revoking}
                        onClick={() => setConfirmRevokeId(null)}
                      >
                        {t("mcp.cancelBtn")}
                      </Button>
                    </>
                  ) : (
                    <Button
                      variant="plain"
                      className="mcp-row-btn is-quiet-danger"
                      disabled={revoking}
                      onClick={() => setConfirmRevokeId(k.id)}
                    >
                      {t("mcp.revokeBtn")}
                    </Button>
                  )}
                </div>
                <GrantedAccess client={k} />
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
