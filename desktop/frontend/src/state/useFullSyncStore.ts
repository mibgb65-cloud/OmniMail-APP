import { useCallback, useEffect, useState } from "react";
import { t } from "../i18n";
import { accountApi, parseBackendError } from "../services/backendClient";
import { normalizeFullSyncStatus, type FullSyncState } from "../types/fullSync";
import type { ToastNotice } from "../types/ui";

export function useFullSyncStore(
  activeProfileId: string | undefined,
  accountCount: number,
  pushToast: (notice: Omit<ToastNotice, "id">) => void,
) {
  const [byAccount, setByAccount] = useState<Map<string, FullSyncState>>(
    () => new Map(),
  );

  const applyList = useCallback((list: FullSyncState[]) => {
    const next = new Map<string, FullSyncState>();
    for (const item of list) {
      if (!item.accountId) continue;
      next.set(item.accountId, {
        ...item,
        state: normalizeFullSyncStatus(item.state),
      });
    }
    setByAccount(next);
  }, []);

  const reload = useCallback(async () => {
    try {
      const list = await accountApi.getFullSyncStates();
      applyList(list);
    } catch {
      // 忽略启动初期或加密配置解锁前的暂态读取错误
    }
  }, [applyList]);

  useEffect(() => {
    let cancelled = false;
    accountApi
      .getFullSyncStates()
      .then((list) => {
        if (!cancelled) applyList(list);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [activeProfileId, accountCount, applyList]);

  const upsertProgress = useCallback((payload: FullSyncState) => {
    setByAccount((prev) => {
      const next = new Map(prev);
      next.set(payload.accountId, {
        ...payload,
        state: normalizeFullSyncStatus(payload.state),
      });
      return next;
    });
  }, []);

  const resetForSwitch = useCallback(() => {
    setByAccount(new Map());
  }, []);

  const startFullSync = useCallback(
    async (accountId = "", includeJunk = false) => {
      try {
        const list = await accountApi.startFullHistorySync(
          accountId,
          includeJunk,
        );
        applyList(list);
        pushToast({
          tone: "info",
          title: t("fullSync.startedToast"),
        });
      } catch (err) {
        pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      }
    },
    [applyList, pushToast],
  );

  const pauseFullSync = useCallback(
    async (accountId = "") => {
      try {
        const list = await accountApi.pauseFullHistorySync(accountId);
        applyList(list);
      } catch (err) {
        pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      }
    },
    [applyList, pushToast],
  );

  const cancelFullSync = useCallback(
    async (accountId = "") => {
      try {
        const list = await accountApi.cancelFullHistorySync(accountId);
        applyList(list);
      } catch (err) {
        pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      }
    },
    [applyList, pushToast],
  );

  return {
    byAccount,
    reload,
    upsertProgress,
    resetForSwitch,
    startFullSync,
    pauseFullSync,
    cancelFullSync,
  };
}
