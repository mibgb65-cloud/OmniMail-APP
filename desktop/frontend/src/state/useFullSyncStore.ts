import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { t } from "../i18n";
import { accountApi, parseBackendError } from "../services/backendClient";
import type { FullSyncState } from "../types/fullSync";
import type { ToastNotice } from "../types/ui";
import {
  mergeFullSyncEntry,
  mergeFullSyncList,
  useFullSyncReconcile,
  type FullSyncListMergeOptions,
} from "./useFullSyncReconcile";

const EMPTY_MAP = new Map<string, FullSyncState>();

interface ScopedFullSyncState {
  profileId: string | undefined;
  map: Map<string, FullSyncState>;
}

export function useFullSyncStore(
  activeProfileId: string | undefined,
  accountCount: number,
  pushToast: (notice: Omit<ToastNotice, "id">) => void,
) {
  const [scoped, setScoped] = useState<ScopedFullSyncState>(() => ({
    profileId: activeProfileId,
    map: new Map(),
  }));
  const generationRef = useRef(0);
  const lastProfileRef = useRef(activeProfileId);

  const byAccount =
    scoped.profileId === activeProfileId ? scoped.map : EMPTY_MAP;

  const applyList = useCallback(
    (list: FullSyncState[], options: FullSyncListMergeOptions = {}) => {
      setScoped((prev) => {
        const base = prev.profileId === activeProfileId ? prev.map : EMPTY_MAP;
        return {
          profileId: activeProfileId,
          map: mergeFullSyncList(base, list, options),
        };
      });
    },
    [activeProfileId],
  );

  const reload = useCallback(async () => {
    const gen = generationRef.current;
    try {
      const list = await accountApi.getFullSyncStates();
      if (gen !== generationRef.current) return;
      applyList(list, { source: "snapshot" });
    } catch {
      // 忽略启动初期或加密配置解锁前的暂态读取错误
    }
  }, [applyList]);

  useEffect(() => {
    if (lastProfileRef.current !== activeProfileId) {
      lastProfileRef.current = activeProfileId;
      generationRef.current += 1;
    }
    const gen = generationRef.current;
    let cancelled = false;
    accountApi
      .getFullSyncStates()
      .then((list) => {
        if (!cancelled && gen === generationRef.current) {
          applyList(list, { source: "snapshot" });
        }
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [activeProfileId, accountCount, applyList]);

  const hasRunning = useMemo(() => {
    for (const st of byAccount.values()) {
      if (st.state === "running") return true;
    }
    return false;
  }, [byAccount]);

  useFullSyncReconcile({
    hasRunning,
    onReconcile: reload,
  });

  const upsertProgress = useCallback(
    (payload: FullSyncState) => {
      if (!payload.accountId) return;
      setScoped((prev) => {
        const base = prev.profileId === activeProfileId ? prev.map : EMPTY_MAP;
        const current = base.get(payload.accountId);
        const merged = mergeFullSyncEntry(current, payload, {
          source: "event",
        });
        if (merged === current && prev.profileId === activeProfileId) {
          return prev;
        }
        const next = new Map(base);
        next.set(payload.accountId, merged);
        return { profileId: activeProfileId, map: next };
      });
    },
    [activeProfileId],
  );

  const resetForSwitch = useCallback(() => {
    generationRef.current += 1;
    setScoped({ profileId: activeProfileId, map: new Map() });
  }, [activeProfileId]);

  const startFullSync = useCallback(
    async (accountId = "", includeJunk = false) => {
      const gen = generationRef.current;
      try {
        const list = await accountApi.startFullHistorySync(
          accountId,
          includeJunk,
        );
        if (gen !== generationRef.current) return;
        applyList(list, { source: "action" });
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
      const gen = generationRef.current;
      try {
        const list = await accountApi.pauseFullHistorySync(accountId);
        if (gen !== generationRef.current) return;
        applyList(list, { source: "action" });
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
      const gen = generationRef.current;
      try {
        const list = await accountApi.cancelFullHistorySync(accountId);
        if (gen !== generationRef.current) return;
        applyList(list, {
          source: "action",
          forceAccountId: accountId || "*",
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
