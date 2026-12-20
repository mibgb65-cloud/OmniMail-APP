import type { ProviderId } from "./account";
import type { AccountProxy } from "../services/accountProxyApi";
import type { AttachmentItem, MarkAllReadScope } from "./mail";
import type { MailAiAction } from "./mailAi";
import type { SettingsTabId } from "./settings";

export type WorkspaceScreen =
  | "mail"
  | "contacts"
  | "onboarding"
  | "muse"
  | "workbuddy"
  | "calendar"
  | "todo";

export type RuntimeBannerMode =
  "none" | "offline" | "auth-expired" | "auto-reply" | "partial-sync";

export type DangerConfirmKind =
  | "mark-all-read"
  | "remove-account"
  | "delete-profile"
  | "empty-trash"
  | "permanent-delete"
  | "discard-draft"
  | "delete-label"
  | "wipe-local-data"
  | "no-subject-send";

export type UpdateStage =
  "checking" | "available" | "downloading" | "failed" | "ready";

export interface LightboxImageItem {
  id: string;
  src: string;
  name: string;
  sourceLabel?: string;
  attachmentId?: string;
  width?: number;
  height?: number;
}

export type OverlayModal =
  | { type: "none" }
  | {
      type: "settings";
      tab: SettingsTabId;
      accountId?: string;
      focusProxy?: boolean;
      automationSender?: string;
      automationHistory?: boolean;
    }
  | { type: "command-palette" }
  | { type: "advanced-search" }
  | { type: "add-account" }
  | {
      type: "provider-guide";
      provider: ProviderId;
      restoreTaskId?: string;
      proxy?: AccountProxy;
    }
  | {
      type: "oauth-flow";
      provider: ProviderId;
      stage: "waiting" | "incomplete";
      accountId?: string;
      proxy?: AccountProxy;
      restoreTaskId?: string;
    }
  | { type: "manual-imap"; restoreTaskId?: string; proxy?: AccountProxy }
  | { type: "muse-connect"; restoreTaskId?: string }
  | { type: "workbuddy-connect"; restoreTaskId?: string }
  | {
      type: "profile-manage";
      mode?: "switch" | "create" | "unlock";
      targetProfileId?: string;
    }
  | { type: "legal-doc"; doc: "terms" | "privacy" }
  | {
      type: "ai-consent";
      actionLabel: string;
      action: MailAiAction;
      mailId: string;
      profileId: string;
    }
  | { type: "snooze"; mailIds: string[] }
  | {
      type: "reply-reminder";
      mail: import("../state/useReplyReminders").ReplyTarget;
    }
  | {
      type: "label-manage";
      mailIds?: string[];
      mode?: "assign" | "create" | "rename";
      labelId?: string;
    }
  | { type: "move-folder"; mailIds: string[] }
  | { type: "folders" }
  | { type: "manage-folder"; folderId: string; remove: boolean }
  | { type: "create-folder"; accountId?: string; parentId?: string }
  | { type: "schedule-send"; draftId: string }
  | {
      type: "attachment-preview";
      attachment: AttachmentItem;
      attachments: AttachmentItem[];
      profileId: string;
      mailSubject: string;
    }
  | {
      type: "image-lightbox";
      images: LightboxImageItem[];
      initialIndex: number;
    }
  | { type: "attachment-transfer"; mode: "transfer" | "oversized" }
  | { type: "mail-source"; mailId: string }
  | { type: "print-export"; mailId: string }
  | {
      type: "external-link";
      url: string;
      displayText?: string;
      mailDanger?: boolean;
    }
  | {
      type: "rule-editor";
      ruleId?: string;
      seed?: { accountId: string; sender?: string; folderId?: string };
    }
  | { type: "account-server"; accountId: string }
  | { type: "diagnostics"; accountId: string }
  | { type: "backup-migration" }
  | { type: "mail-import"; accountId?: string }
  | { type: "data-dir-migrate" }
  | { type: "contact-edit"; contactId?: string; group?: string }
  | { type: "contact-groups"; group?: string }
  | { type: "contact-backup" }
  | {
      type: "enterprise-directory";
      draftId?: string;
      field?: "to" | "cc" | "bcc";
    }
  | { type: "contact-duplicates"; mode: "review" | "confirm-all" }
  | {
      type: "danger-confirm";
      kind: DangerConfirmKind;
      markAllScope?: MarkAllReadScope;
      targetId?: string;
      targetLabel?: string;
    }
  | { type: "update-flow"; stage: UpdateStage }
  | { type: "desktop-extras"; tab: "tray" | "notifications" };

export interface ToastNotice {
  id: string;
  tone: "info" | "success" | "warning" | "danger";
  title: string;
  detail?: string;
  actionLabel?: string;
  onAction?: () => void;
  durationMs?: number;
  exiting?: boolean;
}
