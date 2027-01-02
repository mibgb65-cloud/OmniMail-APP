import { useCallback, useEffect, useRef, useState } from "react";
import { importNotice } from "./mailImportResult";
import { mailImportApi, parseBackendError } from "../services/backendClient";
import {
  IDLE_MAIL_IMPORT_STATE,
  isMailImportActive,
  type MailImportJobState,
  type MailImportRequest,
} from "../types/mailImport";
import type { ToastNotice } from "../types/ui";
import type { ClientImportRequest } from "../types/clientImport";

export function useMailImportStore(
  activeProfileId: string | undefined,
  onCompletedRefresh: () => void,
  pushToast: (notice: Omit<ToastNotice, "id">) => void,
  showResults?: () => void,
) {
  const [job, setJob] = useState<MailImportJobState>(IDLE_MAIL_IMPORT_STATE);
  const revision = useRef(0);
  const visibleReports = useRef(0);
  const watchReport = useCallback(() => {
    visibleReports.current++;
    return () => {
      visibleReports.current--;
    };
  }, []);
  const lastJob = useRef(job);

  useEffect(() => {
    let active = true;
    const initial = revision.current;
    void mailImportApi
      .getState()
      .then((snap) => {
        if (
          active &&
          initial === revision.current &&
          (!snap.profileId || snap.profileId === activeProfileId)
        ) {
          lastJob.current = snap;
          setJob(snap);
        }
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [activeProfileId]);

  const applyProgress = useCallback(
    (next: MailImportJobState) => {
      if (next.profileId && next.profileId !== activeProfileId) return;
      const last = lastJob.current;
      if (
        last.jobId &&
        (last.startedAtMs > next.startedAtMs ||
          (last.jobId === next.jobId &&
            (!isMailImportActive(last.status) ||
              (last.status === "running" && next.status === "scanning"))))
      )
        return;
      lastJob.current = next;
      revision.current++;
      setJob(next);

      if (!isMailImportActive(next.status) && next.status !== "idle") {
        onCompletedRefresh();
        if (visibleReports.current > 0) return;
        const open =
          showResults &&
          (() => {
            if (lastJob.current.jobId === next.jobId) showResults();
          });
        pushToast(importNotice(next, open));
      }
    },
    [activeProfileId, onCompletedRefresh, pushToast, showResults],
  );

  const startJob = useCallback(
    async (start: () => Promise<MailImportJobState>) => {
      const before = revision.current;
      try {
        const snap = await start();
        if (revision.current === before) applyProgress(snap);
        return snap.profileId && snap.profileId !== activeProfileId
          ? null
          : snap;
      } catch (err) {
        pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
        return null;
      }
    },
    [activeProfileId, applyProgress, pushToast],
  );

  const cancelImport = useCallback(async () => {
    const before = revision.current;
    try {
      const snap = await mailImportApi.cancelImport(job.jobId);
      if (revision.current === before && !isMailImportActive(snap.status))
        applyProgress(snap);
    } catch (err) {
      pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    }
  }, [job.jobId, pushToast, applyProgress]);

  const resetJob = useCallback(async () => {
    const before = ++revision.current;
    try {
      const snap = await mailImportApi.resetState();
      if (before !== revision.current) return;
      // 关闭终态后仍保留已结束的任务标识，防止迟到事件重新打开进度。
      if (snap.jobId) lastJob.current = snap;
      setJob(snap);
    } catch {
      if (before !== revision.current) return;
      setJob(IDLE_MAIL_IMPORT_STATE);
    }
  }, []);

  const resetForSwitch = useCallback(() => {
    revision.current++;
    lastJob.current = IDLE_MAIL_IMPORT_STATE;
    setJob(IDLE_MAIL_IMPORT_STATE);
  }, []);

  return {
    job,
    isActive: isMailImportActive(job.status),
    applyProgress,
    watchReport,
    startImport: (req: MailImportRequest | ClientImportRequest) =>
      startJob(() => mailImportApi.startImport(req)),
    syncImported: (...args: Parameters<typeof mailImportApi.syncImported>) =>
      startJob(() => mailImportApi.syncImported(...args)),
    cancelImport,
    resetJob,
    resetForSwitch,
  };
}
