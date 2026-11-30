import { useCallback } from "react";
import { t } from "../i18n";
import { mcpApi, parseBackendError } from "../services/backendClient";
import type {
  McpClientKey,
  McpCreateKeyInput,
  McpCreateKeyResult,
  McpUpdateKeyInput,
} from "../types/mcp";

export function useMcpClientActions(params: {
  refreshAll: () => Promise<void>;
  openSavedDraft: (draftId: string) => void;
  setKeyModalMode: (
    next:
      | { open: false }
      | { open: true; editing?: McpClientKey; created?: McpCreateKeyResult },
  ) => void;
  pushToast: (n: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}) {
  const { refreshAll, openSavedDraft, setKeyModalMode, pushToast } = params;

  const toastErr = useCallback(
    async (err: unknown) => {
      pushToast({ tone: "danger", title: parseBackendError(err).message });
      await refreshAll();
    },
    [pushToast, refreshAll],
  );

  const createKey = useCallback(
    async (input: McpCreateKeyInput) => {
      const res = await mcpApi.createClientKey(input);
      setKeyModalMode({ open: true, created: res });
      await refreshAll();
      return res;
    },
    [refreshAll, setKeyModalMode],
  );

  const updateKey = useCallback(
    async (input: McpUpdateKeyInput) => {
      await mcpApi.updateClientKey(input);
      setKeyModalMode({ open: false });
      pushToast({ tone: "success", title: t("mcp.savedKeyToast") });
      await refreshAll();
    },
    [pushToast, refreshAll, setKeyModalMode],
  );

  const revokeKey = useCallback(
    async (item: McpClientKey) => {
      await mcpApi.revokeClientKey(item.id);
      pushToast({
        tone: "info",
        title: t("mcp.revokedToast", { name: item.name }),
      });
      await refreshAll();
    },
    [pushToast, refreshAll],
  );

  const approveRequest = useCallback(
    async (id: string) =>
      mcpApi.approveSendRequest(id).then(async () => {
        pushToast({ tone: "success", title: t("mcp.approvedQueuedToast") });
        await refreshAll();
      }, toastErr),
    [pushToast, refreshAll, toastErr],
  );

  const openApprovalInCompose = useCallback(
    async (id: string) =>
      mcpApi.openApprovalInCompose(id).then(async (draftId) => {
        if (draftId) openSavedDraft(draftId);
        pushToast({ tone: "info", title: t("mcp.openedInComposeToast") });
        await refreshAll();
      }, toastErr),
    [openSavedDraft, pushToast, refreshAll, toastErr],
  );

  const rejectRequest = useCallback(
    async (id: string) =>
      mcpApi.rejectSendRequest(id).then(async () => {
        pushToast({ tone: "info", title: t("mcp.rejectedKeepDraftToast") });
        await refreshAll();
      }, toastErr),
    [pushToast, refreshAll, toastErr],
  );

  return {
    toastErr,
    createKey,
    updateKey,
    revokeKey,
    approveRequest,
    openApprovalInCompose,
    rejectRequest,
  };
}
