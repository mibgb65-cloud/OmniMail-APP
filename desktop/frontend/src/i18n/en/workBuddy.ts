import type {
  workbuddy as zhWB,
  workbuddyErrors as zhWBErrors,
} from "../zh/workBuddy.ts";

export const workbuddy: typeof zhWB = {
  providerName: "WorkBuddy Agent Mail",
  providerDomain: "workbuddy.cn",
  addModalCardSub: "Browser authorization · Agent mailbox",
  addModalCardBadge: "Official Auth",
  connectHeading: "Connect WorkBuddy Mail",
  summaryPill: "Browser sign-in",

  prepStep1: "Set up an agent mailbox in WorkBuddy first.",
  prepStep2: "Sign in to WorkBuddy in your browser and grant access.",
  prepStep3: "Check the detected address and confirm to connect.",
  footerNote:
    "Sign-in details are encrypted in this workspace. Disconnect in Settings.",

  authFieldLabel: "Browser Authorization",
  authCardTitle: "Tencent WorkBuddy Official Authorization",
  authStageIdle: "Not Authorized",
  authStagePolling: "Awaiting Authorization",
  authStageAuthorized: "Authorized",
  authStageNotBound: "Mailbox Not Activated",
  authCardDescIdle: "Sign in to WorkBuddy and grant access in your browser.",
  authCardDescPolling:
    "Confirm access in your browser. This page will update automatically.",
  authCardDescAuthorized:
    "Access granted. Check the address before connecting.",

  notBoundTitle: "Agent Mail Is Not Activated Yet",
  notBoundDesc:
    "Activate and bind Agent Mail in the Tencent WorkBuddy client or official portal first, then click 'Re-authorize' to sync.",
  statusDeactivatedHint:
    "This Agent Mail address is paused; existing messages remain available to read.",
  statusSuspendedHint:
    "Current Agent Mail status is {status}. Please check your WorkBuddy account portal.",

  startAuthBtn: "Authorize in Browser",
  cancelAuthBtn: "Cancel",
  reauthorizeBtn: "Re-authorize",

  detectedEmailLabel: "Detected Email Address",
  detectedEmailPlaceholder: "Filled in after authorization",
  authVerifiedPill: "Auth Verified",

  accountNameLabel: "Account Name",
  accountNamePlaceholder: "Enter a display name",
  defaultAccountName: "WorkBuddy Agent Mail",

  connectionModeLabel: "Connection Mode",
  connectionModeValue: "View messages and download attachments",

  infoBannerTitle: "Access and email address will be checked before connecting",
  infoBannerDesc: "Disconnect this account in Settings.",
  infoBannerReadyDesc: "Connect to {email} to see sent and received mail.",

  completeConnectBtn: "Complete & Connect",
  connectingBtn: "Connecting…",
  connectedBtn: "Connected",
  retryConnectBtn: "Retry Connect",
  errorCodeLabel: "Error code: {code}",

  connectedToast: "Connected WorkBuddy Mail {email}",
  disconnectedToast: "Disconnected WorkBuddy Mail {email}",

  sidebarSectionTitle: "Agent Mail",
  sidebarEntryAria: "{name} (WorkBuddy Agent Mail)",
  settingsCardSub: "{email} · Official Browser Auth",
  openViewBtn: "Open Mail",
  disconnectBtn: "Disconnect",

  inboxTab: "Inbox",
  sentTab: "Sent",
  searchPlaceholder: "Search mail",
  clearSearchAria: "Clear search query",
  refreshBtn: "Refresh",
  refreshingBtn: "Refreshing…",
  dailyQuotaBadge: "Daily Quota {remaining}/{limit}",
  quotaCompactBadge: "Quota {remaining}/{limit}",
  lastRefreshedAt: "Synced {time}",
  notRefreshedYet: "Click Refresh to sync latest messages",
  listSubtitle: "{email} · {count} msgs",
  listGroupSyncedAt: "Recent · Synced at {time}",
  listGroupRecent: "Recent messages",
  toggleSearchTip: "Search this Agent mailbox",
  sourceTag: "WorkBuddy",
  fromWorkBuddySuffix: "via WorkBuddy",
  singleThreadMeta: "1 message",
  copySenderBtn: "Copy Sender",
  copiedSenderToast: "Copied sender address: {email}",
  refreshBodyBtn: "Refresh Body",
  copyMailboxBtn: "Copy Address",
  copiedMailboxToast: "Copied Agent Mail address: {email}",
  replyViaRegularBtn: "Reply via Regular Mail",
  footerSyncedStatus: "WorkBuddy mail · Last synced {time}",
  footerIdleStatus: "WorkBuddy agent mailbox",

  listCountLabel: "{count} messages",
  loadMoreBtn: "Load More",
  loadingMoreBtn: "Loading…",
  emptyInboxTitle: "No Messages in Inbox",
  emptySentTitle: "No Sent Messages",
  emptySearchTitle: "No Matching Messages",
  emptyListDesc: "Select Refresh to check for new messages.",
  selectMessageTitle: "Select a message",
  noSubject: "(No subject)",
  senderLabel: "From",
  recipientsLabel: "To",
  ccLabel: "Cc",
  unreadDotAria: "Unread message",

  markReadBtn: "Mark Read",
  alreadyReadLabel: "Read",
  downloadAttachmentBtn: "Save Attachment",
  attachmentsHeading: "Attachments ({count})",
  saveAttachmentItemBtn: "Save As",
  attachmentSavedToast: "Saved attachment: {filename}",
  deleteBtn: "Delete",

  deleteModalTitle: "Delete This Message?",
  deleteModalDesc:
    "“{subject}” will be permanently deleted from WorkBuddy. This can’t be undone.",
  confirmDeleteBtn: "Delete Permanently",
  deletingBtn: "Deleting…",
  deletedToast: "Message deleted",
};

export const workbuddyErrors: typeof zhWBErrors = {
  ERR_WB_AUTH_REQUIRED:
    "WorkBuddy session expired — please re-authorize in your browser",
  ERR_WB_AUTH_TIMEOUT:
    "Browser authorization timed out — please start authorization again",
  ERR_WB_NOT_BOUND:
    "Agent Mail is not activated on this Tencent WorkBuddy account yet",
  ERR_WB_SUSPENDED:
    "This WorkBuddy Agent Mail account is restricted or suspended",
  ERR_WB_QUOTA_EXCEEDED: "Daily Agent Mail operation quota has been reached",
  ERR_WB_RATE_LIMITED: "Too many requests — please try again shortly",
  ERR_WB_ATTACHMENT_TOO_LARGE:
    "This attachment exceeds the 25 MB download limit",
  ERR_WB_GATEWAY_FAILED:
    "Failed to reach WorkBuddy Mail service — please retry later",
  ERR_WB_CANCELLED: "Browser authorization was cancelled",
};
