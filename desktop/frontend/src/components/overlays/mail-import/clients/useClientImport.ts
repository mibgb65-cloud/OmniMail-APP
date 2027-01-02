import { useCallback, useEffect, useRef, useState } from "react";
import {
  mailImportApi,
  parseBackendError,
} from "../../../../services/backendClient";
import { useApp } from "../../../../state/AppContext";
import {
  mapClientSources,
  type Choice,
  type Choices,
  type DiscoveryMode,
  type MailClientPreview,
} from "../../../../types/clientImport";
import { useImportActions } from "../useImportActions";

export function useClientImport(enabled: boolean, initialAccountId?: string) {
  const { workspace, mailImportStore } = useApp();
  const { creatingArchive, createArchive, exportFailures } = useImportActions();
  const lastPreview = useRef("");
  const [preview, setPreview] = useState<MailClientPreview | null>(null);
  const [choices, setChoices] = useState<Choices>({});
  const [error, setError] = useState("");
  const [pendingScan, setPendingScan] = useState(false);
  const [starting, setStarting] = useState(false);
  const [archiveFor, setArchiveFor] = useState("");
  const pending = useRef<AbortController | null>(null);
  const scan = useCallback(async (mode: DiscoveryMode) => {
    pending.current?.abort();
    const controller = new AbortController();
    pending.current = controller;
    try {
      const previous = lastPreview.current;
      const result = await mailImportApi
        .discoverClients(mode, previous, controller.signal)
        .catch((err) => {
          if (
            mode !== "auto" ||
            !previous ||
            controller.signal.aborted ||
            parseBackendError(err).code !== "ERR_INVALID_INPUT"
          )
            throw err;
          // 旧清单可能已由其他导入窗口替换，自动恢复默认目录的探测。
          lastPreview.current = "";
          return mailImportApi.discoverClients("auto", "", controller.signal);
        });
      if (!controller.signal.aborted && result) {
        lastPreview.current = result.id;
        setPreview(result);
        setError("");
        setChoices((old) =>
          Object.fromEntries(
            result.sources
              .filter((row) => old[row.id])
              .map((row) => [row.id, old[row.id]]),
          ),
        );
        setArchiveFor("");
      }
    } catch (err) {
      if (!controller.signal.aborted) {
        const detail = parseBackendError(err);
        if (detail.code === "ERR_INVALID_INPUT") lastPreview.current = "";
        setError(detail.message);
      }
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        setPendingScan(false);
      }
    }
  }, []);
  const ready = Boolean(preview || error);
  const scanning = pendingScan || (enabled && !ready);
  useEffect(() => {
    if (!enabled) return;
    // 等当前挂载稳定后再探测，避免快速切换步骤时重复遍历本机存档。
    const timer = ready
      ? undefined
      : window.setTimeout(() => void scan("auto"), 0);
    return () => {
      window.clearTimeout(timer);
      pending.current?.abort();
    };
  }, [enabled, ready, scan]);
  const rows = mapClientSources(
    preview?.sources ?? [],
    workspace.accounts,
    choices,
    initialAccountId,
  );
  const selected = rows.filter((row) => row.checked);
  const canRecover = selected.some(
    ({ source, accountId }) =>
      source.client === "Foxmail" &&
      source.format?.includes("MIME") &&
      workspace.accounts.some(
        (account) =>
          account.id === accountId &&
          account.protocol === "imap" &&
          (account.status === "connected" || account.status === "syncing") &&
          account.email.trim().toLowerCase() ===
            source.email.trim().toLowerCase(),
      ),
  );
  const missing = selected.filter((row) => !row.accountId).length;
  const busy = scanning || creatingArchive || starting;
  const canStart = Boolean(
    !busy &&
    !archiveFor &&
    !error &&
    preview?.id &&
    selected.length &&
    !missing,
  );
  const update = (ids: string[], change: Choice) => {
    setChoices((old) => {
      const next = { ...old };
      for (const id of ids) next[id] = { ...old[id], ...change };
      return next;
    });
  };
  const assign = (id: string, accountId: string) => {
    if (accountId === "new-archive") {
      setArchiveFor(id);
      return;
    }
    setArchiveFor("");
    update([id], { accountId, checked: true });
  };
  const start = async () => {
    if (!preview || !canStart) return;
    setStarting(true);
    try {
      const started = await mailImportStore.startImport({
        previewId: preview.id,
        selections: selected.map(({ source, accountId }) => ({
          sourceId: source.id,
          accountId,
          automatic: !choices[source.id]?.accountId,
        })),
      });
      setPreview(null);
      return started;
    } finally {
      setStarting(false);
    }
  };
  return {
    rows,
    canRecover,
    exportFailures,
    busy,
    starting,
    scanning,
    creatingArchive,
    archiveFor,
    canStart,
    error,
    missing,
    selected,
    notices: preview?.notices ?? [],
    scan: (mode: DiscoveryMode) => {
      setPendingScan(true);
      return scan(mode);
    },
    update,
    assign,
    start,
    closeArchive: () => setArchiveFor(""),
    addArchive: async (name: string, email: string) => {
      const id = await createArchive(name, email);
      if (!id) return false;
      assign(archiveFor, id);
      return true;
    },
  };
}
export type ImportPlan = ReturnType<typeof useClientImport>;
