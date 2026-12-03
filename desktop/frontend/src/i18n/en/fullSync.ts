import type { fullSync as zhFullSync } from "../zh/fullSync.ts";

export const fullSync = {
  last365Days: "Last 1 year",
  allHistoryOption: "All history (Full sync)",
  cardTitle: "Full History Mail Sync",
  cardDesc:
    "Quietly fetches all older server messages in the background without triggering notifications, keeping search and chat history complete.",
  includeJunkLabel: "Include Spam and Trash folders",
  startAllBtn: "Pull all accounts",
  pauseAllBtn: "Pause all",
  resumeAllBtn: "Resume all",
  startBtn: "Pull full history",
  pauseBtn: "Pause",
  resumeBtn: "Resume",
  cancelBtn: "Cancel",
  startedToast: "Background full history sync started",
  statusIdle: "Idle · Account {local} / {remote} cached",
  statusRunning: "Syncing {folder} · Account {local} / {remote} cached",
  statusRunningFolder:
    "Syncing {folder} ({folderLocal} / {folderRemote}) · Account {local} / {remote}",
  statusRunningNoTotal: "Syncing {folder} · {fetched} fetched",
  statusRetrying:
    "Retrying {folder} ({error}) · Account {local} / {remote} cached",
  statusRetryingNoTotal: "Retrying {folder} ({error}) · {fetched} fetched",
  retryingReasonFallback: "waiting to retry",
  statusPaused: "Paused · Account {local} / {remote} cached",
  statusCompleted: "Available history synced ({local} in account)",
  statusError: "Paused: {error}",
  folderInbox: "Inbox",
  folderSent: "Sent",
  folderArchive: "Archive",
  folderDrafts: "Drafts",
  folderSpam: "Spam",
  folderTrash: "Trash",
  providerRangeTip:
    "Tip: Providers like QQ Mail and NetEase (163/126) restrict IMAP to the last 30 days by default. Enable 'Receive All Mail' in your webmail POP3/IMAP settings to sync older history.",
  popoverSectionTitle: "Background History Sync",
  popoverProgress: "{local} / {remote}",
  chatIncompleteHint:
    "Older server history isn't fully cached yet; earlier messages with this contact may be missing",
  chatRunningHint:
    "Background history sync in progress ({local} / {remote}); you can prioritize this contact now",
  chatBackfillBtn: "Fetch older messages",
  chatBackfillingBtn: "Searching server…",
  chatOpenFullSyncBtn: "Sync settings",
  chatBackfillAddedToast:
    "Fetched {count, plural, one {# older message} other {# older messages}} from server",
  chatBackfillNoneToast: "No older unsynced messages found on server",
  accountCardTitle: "Full History Cache",
  accountCardDesc:
    "Resumably download all remote historical messages for this account into local storage.",
} satisfies typeof zhFullSync;
