import type { TranslationKey } from "../i18n";
import type { FullSyncState } from "../types/fullSync";

type TranslateFn = (
  key: TranslationKey,
  params?: Record<string, string | number>,
) => string;

export function formatFullSyncFolder(
  folder: string | undefined,
  t: TranslateFn,
): string {
  switch (folder) {
    case "inbox":
      return t("fullSync.folderInbox");
    case "sent":
      return t("fullSync.folderSent");
    case "archive":
      return t("fullSync.folderArchive");
    case "drafts":
      return t("fullSync.folderDrafts");
    case "spam":
      return t("fullSync.folderSpam");
    case "trash":
      return t("fullSync.folderTrash");
    default:
      return folder || t("fullSync.folderInbox");
  }
}

export function calcFullSyncPercent(st?: FullSyncState): number {
  if (!st) return 0;
  if (st.state === "completed") return 100;
  if (st.remoteTotal > 0) {
    const pct = Math.round((st.localSynced / st.remoteTotal) * 100);
    return Math.max(0, Math.min(99, pct));
  }
  return st.state === "running" ? 15 : 0;
}

export function formatFullSyncStatusText(
  st: FullSyncState | undefined,
  t: TranslateFn,
): string {
  if (!st) {
    return t("fullSync.statusIdle", { local: 0, remote: 0 });
  }
  const local = st.localSynced;
  const remote = Math.max(st.remoteTotal, st.localSynced);
  const folder = formatFullSyncFolder(st.currentFolder, t);
  if (st.state === "running") {
    if (st.phase === "retrying") {
      const error =
        st.lastError?.trim() || t("fullSync.retryingReasonFallback");
      return remote > 0
        ? t("fullSync.statusRetrying", { folder, error, local, remote })
        : t("fullSync.statusRetryingNoTotal", {
            folder,
            error,
            fetched: st.fetchedCount,
          });
    }
    if ((st.currentFolderTotal ?? 0) > 0) {
      const folderLocal = Math.max(0, st.currentFolderSynced ?? 0);
      const folderRemote = Math.max(st.currentFolderTotal ?? 0, folderLocal);
      const acctRemote = Math.max(remote, folderRemote);
      return t("fullSync.statusRunningFolder", {
        folder,
        folderLocal,
        folderRemote,
        local,
        remote: acctRemote,
      });
    }
    return remote > 0
      ? t("fullSync.statusRunning", { folder, local, remote })
      : t("fullSync.statusRunningNoTotal", {
          folder,
          fetched: st.fetchedCount,
        });
  }
  if (st.state === "paused") {
    return t("fullSync.statusPaused", { local, remote });
  }
  if (st.state === "completed") {
    return t("fullSync.statusCompleted", { local });
  }
  if (st.state === "error") {
    return t("fullSync.statusError", { error: st.lastError || "-" });
  }
  return t("fullSync.statusIdle", { local, remote });
}
