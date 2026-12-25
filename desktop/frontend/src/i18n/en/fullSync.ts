import type { fullSync as zhFullSync } from "../zh/fullSync.ts";

export const fullSync = {
  downloaded: "{size} downloaded",
  liveBatch: "Batch {done}/{total}",
  liveBatches: "{count} batches · {done}/{total}",
  last365Days: "Last 1 year",
  allHistoryOption: "All mail",
  cardTitle: "Sync mail history",
  cardDesc:
    "Older messages are saved on this device for offline reading. You won’t get notifications for them.",
  includeJunkLabel: "Include Spam and Trash",
  startAllBtn: "Sync all accounts",
  pauseAllBtn: "Pause all",
  resumeAllBtn: "Resume all",
  startBtn: "Sync all mail",
  pauseBtn: "Pause",
  resumeBtn: "Resume",
  cancelBtn: "Cancel",
  startedToast: "Mail history sync started",
  statusIdle: "Not started · {local} / {remote} in this account",
  statusRunning: "Syncing {folder} · Account {local} / {remote}",
  statusRunningFolder:
    "Syncing {folder} ({folderLocal} / {folderRemote}) · Account {local} / {remote}",
  statusRunningNoTotal: "Syncing {folder} · {fetched} synced this time",
  statusRetrying: "Retrying {folder} ({error}) · Account {local} / {remote}",
  statusRetryingNoTotal:
    "Retrying {folder} ({error}) · {fetched} synced this time",
  statusPaused: "Paused · Account {local} / {remote}",
  statusCompleted: "Available mail synced · {local} in this account",
  statusPendingBodies: "{local} synced · {count} pending background retry",
  folderInbox: "Inbox",
  folderSent: "Sent",
  folderArchive: "Archive",
  folderDrafts: "Drafts",
  folderSpam: "Spam",
  folderTrash: "Trash",
  providerRangeTip:
    "Some providers limit how far back IMAP can sync. To get older mail, open your webmail IMAP settings and select all mail.",
  popoverSectionTitle: "Mail history sync",
  popoverProgress: "{local} / {remote}",
  chatIncompleteHint:
    "Mail history is still incomplete. Earlier messages may be missing.",
  chatRunningHint:
    "Syncing mail history ({local} / {remote}). You can prioritize this contact.",
  chatBackfillBtn: "Sync earlier messages",
  chatBackfillingBtn: "Looking for earlier messages…",
  chatOpenFullSyncBtn: "Sync settings",
  chatBackfillAddedToast: "Synced {count} earlier messages",
  chatBackfillNoneToast: "No earlier messages found on the server",
  accountCardTitle: "Sync mail history",
  accountCardDesc:
    "Sync this account’s mail history to this device. Resume if interrupted.",
} satisfies typeof zhFullSync;
