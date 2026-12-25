import { useCallback, useEffect, useRef, useState } from "react";
import { mcpApi, parseBackendError } from "../services/backendClient";
import type {
  McpAuditFilterCategory,
  McpAuditLog,
  McpClientKey,
  McpCreateKeyResult,
  McpSendApproval,
  McpServerStatus,
  McpTransport,
} from "../types/mcp";
import type { AppSettings } from "../types/settings";
import { useMcpClientActions } from "./useMcpClientActions";
import { useMcpRuntimeEvents } from "./useMcpRuntimeEvents";

const DEFAULT_STATUS: McpServerStatus = {
  enabled: false,
  paused: false,
  running: false,
  port: 42891,
  endpointUrl: "http://127.0.0.1:42891/mcp",
  activeProfileId: "personal",
  activeProfileName: "",
  profileLocked: false,
  activeClientCount: 0,
  todayCallCount: 0,
  pendingApprovalCount: 0,
  hardBlockedTodayCount: 0,
  guardedTodayCount: 0,
};

interface McpStoreDeps {
  activeProfileId: string;
  applySettingsFromBackend: (
    patch: Partial<AppSettings>,
    profileId?: string,
  ) => void;
  openSavedDraft: (draftId: string) => void;
  pushToast: (n: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}

export function useMcpStore(deps: McpStoreDeps) {
  const [status, setStatus] = useState<McpServerStatus>(DEFAULT_STATUS);
  const [keys, setKeys] = useState<McpClientKey[]>([]);
  const [approvals, setApprovals] = useState<McpSendApproval[]>([]);
  const [auditLogs, setAuditLogs] = useState<McpAuditLog[]>([]);
  const [auditFilter, setAuditFilter] = useState<McpAuditFilterCategory>("all");
  const [focusedApprovalId, setFocusedApprovalId] = useState("");
  const [keyModalMode, setKeyModalMode] = useState<
    | { open: false }
    | {
        open: true;
        transport?: McpTransport;
        editing?: McpClientKey;
        created?: McpCreateKeyResult;
      }
  >({ open: false });

  const filterRef = useRef(auditFilter);
  const auditRevision = useRef(0);
  const refreshRevision = useRef(0);
  const depsRef = useRef(deps);
  useEffect(() => {
    depsRef.current = deps;
  }, [deps]);

  const refreshAll = useCallback(async (filter = filterRef.current) => {
    const revision = ++refreshRevision.current;
    const audit = ++auditRevision.current;
    try {
      const [st, ks, aps, logs] = await Promise.all([
        mcpApi.getStatus(),
        mcpApi.listClientKeys(),
        mcpApi.listPendingApprovals(),
        mcpApi.listAuditLogs(filter, 80),
      ]);
      if (revision !== refreshRevision.current) return;
      setStatus(st);
      setKeys(ks);
      setApprovals(aps);
      if (audit === auditRevision.current) setAuditLogs(logs);
    } catch {
      // PIN 未解锁时静默保持默认安全态
    }
  }, []);

  useEffect(() => {
    void refreshAll();
  }, [deps.activeProfileId, refreshAll]);

  useMcpRuntimeEvents({
    onRefresh: () => void refreshAll(),
    onProfileSwitched: () => {
      setFocusedApprovalId("");
      setKeyModalMode({ open: false });
      void refreshAll();
    },
    onOpenDraft: (draftId) => depsRef.current.openSavedDraft(draftId),
  });

  const actions = useMcpClientActions({
    refreshAll,
    openSavedDraft: deps.openSavedDraft,
    setKeyModalMode,
    pushToast: deps.pushToast,
  });

  const updateServerConfig = useCallback(
    async (enabled: boolean, port: number) => {
      const profileId = depsRef.current.activeProfileId;
      try {
        const st = await mcpApi.updateServerConfig(enabled, port);
        if (depsRef.current.activeProfileId !== profileId)
          return { ok: true as const };
        setStatus(st);
        depsRef.current.applySettingsFromBackend(
          {
            mcpEnabled: st.enabled,
            mcpPort: st.port,
            mcpPaused: st.paused,
          },
          profileId,
        );
        return { ok: true as const };
      } catch (err) {
        const parsed = parseBackendError(err);
        await refreshAll();
        depsRef.current.pushToast({ tone: "danger", title: parsed.message });
        return { ok: false as const, error: parsed };
      }
    },
    [refreshAll],
  );

  const togglePaused = useCallback(
    async (paused: boolean) => {
      const profileId = depsRef.current.activeProfileId;
      try {
        const st = await mcpApi.setPaused(paused);
        if (depsRef.current.activeProfileId !== profileId) return;
        setStatus(st);
        depsRef.current.applySettingsFromBackend(
          { mcpPaused: st.paused },
          profileId,
        );
      } catch (err) {
        await actions.toastErr(err);
      }
    },
    [actions],
  );

  const changeAuditFilter = useCallback(
    async (next: McpAuditFilterCategory) => {
      const audit = ++auditRevision.current;
      filterRef.current = next;
      setAuditFilter(next);
      const logs = await mcpApi.listAuditLogs(next, 80).catch(() => []);
      if (audit === auditRevision.current) setAuditLogs(logs);
    },
    [],
  );

  const clearLogs = useCallback(async () => {
    await mcpApi.clearAuditLogs();
    await refreshAll();
  }, [refreshAll]);

  return {
    status,
    keys,
    approvals,
    auditLogs,
    auditFilter,
    focusedApprovalId,
    setFocusedApprovalId,
    keyModalMode,
    setKeyModalMode,
    refreshAll,
    changeAuditFilter,
    updateServerConfig,
    togglePaused,
    clearLogs,
    ...actions,
  };
}
