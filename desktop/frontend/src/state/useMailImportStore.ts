import { useCallback, useEffect, useRef, useState } from "react";
import { t } from "../i18n";
import { mailImportApi, parseBackendError } from "../services/backendClient";
import {
  IDLE_MAIL_IMPORT_STATE,
  isMailImportActive,
  type MailImportJobState,
  type MailImportRequest,
} from "../types/mailImport";
import type { ToastNotice } from "../types/ui";

export function useMailImportStore(
  activeProfileId: string | undefined,
  onCompletedRefresh: () => void,
  pushToast: (notice: Omit<ToastNotice, "id">) => void,
) {
  const [job, setJob] = useState<MailImportJobState>(IDLE_MAIL_IMPORT_STATE);
  const prevStatusRef = useRef(job.status);

  useEffect(() => {
    let active = true;
    void mailImportApi
      .getState()
      .then((snap) => {
        if (active) {
          prevStatusRef.current = snap.status;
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
      const prevStatus = prevStatusRef.current;
      prevStatusRef.current = next.status;
      setJob(next);

      if (isMailImportActive(prevStatus) && !isMailImportActive(next.status)) {
        onCompletedRefresh();
        if (next.status === "completed") {
          pushToast({
            tone: next.uploadFailed || next.failedCount ? "info" : "success",
            title: t("mailImport.toastDoneTitle", {
              imported: next.importedCount,
            }),
            detail: next.uploadRequested
              ? t("mailImport.uploadResult", {
                  uploaded: next.uploadedCount,
                  existing: next.alreadyRemote,
                  failed: next.uploadFailed,
                })
              : next.skippedDuplicate > 0 || next.failedCount > 0
                ? t("mailImport.toastDoneDetail", {
                    skipped: next.skippedDuplicate,
                    failed: next.failedCount,
                  })
                : undefined,
          });
        } else if (next.status === "cancelled") {
          pushToast({
            tone: "info",
            title: t("mailImport.toastCancelledTitle", {
              imported: next.importedCount,
            }),
          });
        } else if (next.status === "failed") {
          pushToast({
            tone: "danger",
            title: t("mailImport.toastFailedTitle"),
            detail: next.errorMessage,
          });
        }
      }
    },
    [onCompletedRefresh, pushToast],
  );

  const startImport = useCallback(
    async (req: MailImportRequest) => {
      try {
        const snap = await mailImportApi.startImport(req);
        if (
          prevStatusRef.current === "idle" ||
          !isMailImportActive(snap.status)
        )
          applyProgress(snap);
        return snap;
      } catch (err) {
        pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
        return null;
      }
    },
    [applyProgress, pushToast],
  );

  const cancelImport = useCallback(async () => {
    try {
      const snap = await mailImportApi.cancelImport(job.jobId);
      if (isMailImportActive(prevStatusRef.current)) applyProgress(snap);
    } catch (err) {
      pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    }
  }, [job.jobId, pushToast, applyProgress]);

  const resetJob = useCallback(async () => {
    try {
      const snap = await mailImportApi.resetState();
      prevStatusRef.current = snap.status;
      setJob(snap);
    } catch {
      prevStatusRef.current = "idle";
      setJob(IDLE_MAIL_IMPORT_STATE);
    }
  }, []);

  const resetForSwitch = useCallback(() => {
    prevStatusRef.current = "idle";
    setJob(IDLE_MAIL_IMPORT_STATE);
  }, []);

  return {
    job,
    isActive: isMailImportActive(job.status),
    applyProgress,
    startImport,
    cancelImport,
    resetJob,
    resetForSwitch,
  };
}
