import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import type { AgentToolInfo } from "../../../../../bindings/omnimail/internal/mcpserver/models";
import { listMailTools } from "../../../../services/agentMcpApi";
import { useI18n } from "../../../../i18n";
import { Button } from "../../../ui/button";
import { isScope } from "./permissions";
import "./catalog.css";

const CatalogContext = createContext<AgentToolInfo[]>([]);
export const usePermissionCatalog = () => useContext(CatalogContext);

export function PermissionCatalog({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  const [catalog, setCatalog] = useState<AgentToolInfo[] | null>();
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const request = listMailTools();
    let active = true;
    request.then(
      (items) => {
        if (!active) return;
        const valid =
          items?.length &&
          items.every(
            (tool) =>
              isScope(tool.scope) &&
              (!tool.extraScope || isScope(tool.extraScope)),
          );
        setCatalog(valid ? items : null);
      },
      () => {
        if (active) setCatalog(null);
      },
    );
    return () => {
      active = false;
      request.cancel?.();
    };
  }, [attempt]);
  return (
    <CatalogContext.Provider value={catalog ?? []}>
      {catalog === undefined && (
        <div role="status" className="text-xs text-muted">
          {t("agentTools.loadTools")}
        </div>
      )}
      {catalog === null && (
        <div className="settings-row" role="alert">
          {t("access.unavailable")}
          <Button
            size="sm"
            variant="secondary"
            onClick={() => {
              setCatalog(undefined);
              setAttempt(attempt + 1);
            }}
          >
            {t("agentTools.retryTools")}
          </Button>
        </div>
      )}
      {children}
    </CatalogContext.Provider>
  );
}
