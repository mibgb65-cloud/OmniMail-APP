import type { ProviderId } from "./account";
import type { InviteSchedule } from "../../bindings/omnimail/internal/mailproto/models";
import type { MailSearchQuery } from "../../bindings/omnimail/internal/search/models";

export type FolderId =
  | `imap:${string}`
  | "inbox"
  | "starred"
  | "snoozed"
  | "sent"
  | "drafts"
  | "archive"
  | "outbox"
  | "scheduled"
  | "spam"
  | "trash";

export type MailFilterTab = "all" | "unread" | "starred" | "attachments";

export interface MarkAllReadScope {
  profileId?: string;
  view?: MailSearchQuery;
  smallOnly?: boolean;
  accountId?: string;
  folder?: FolderId | "all";
  labelId?: string;
  mailIds?: string[];
}
export interface MarkAllReadResult {
  updatedCount: number;
  mailIds: string[];
}

export interface MailLabel {
  id: string;
  name: string;
  color: string;
}

export interface AttachmentItem {
  id: string;
  name: string;
  ext: string;
  sizeText: string;
  sizeBytes: number;
  kind: "pdf" | "image" | "zip" | "ics" | "other";
  status: "remote" | "ready" | "downloading" | "failed" | "oversized";
  progress?: number;
  previewSummary?: string;
  previewUrl?: string;
}

export interface ThreadMessage {
  id: string;
  senderName: string;
  senderEmail: string;
  recipients: string;
  cc?: string;
  bcc?: string;
  timeText: string;
  bodyParagraphs: string[];
  bodyHtml?: string;
  collapsed?: boolean;
}

export interface MeetingInvite {
  startAtMs?: number;
  endAtMs?: number;
  schedule?: InviteSchedule | null;
  method?: string;
  organizerName?: string;
  description?: string;
  timezone?: string;
  isAllDay?: boolean;
  prevDateTimeText?: string;
  title: string;
  monthLabel: string;
  dayNumber: string;
  dateTimeText: string;
  locationText: string;
  meetingLink: string;
  conflictStatus: "free" | "conflict";
  conflictHint?: string;
  icsFileName: string;
  attendees: Array<{
    name: string;
    email?: string;
    role: string;
    status: "organizer" | "accepted" | "tentative" | "pending" | "declined";
  }>;
  rsvp: "organizer" | "pending" | "accepted" | "tentative" | "declined";
}

export interface MailItem {
  senderGroup?: { count: number; unread: number };
  id: string;
  threadId?: string;
  accountId: string;
  accountTag: string;
  provider: ProviderId;
  folder: FolderId;
  senderName: string;
  senderEmail: string;
  replyTo?: string;
  avatarText: string;
  avatarTone: "blue" | "indigo" | "emerald" | "amber" | "slate" | "rose";
  recipients: string;
  cc?: string;
  bcc?: string;
  subject: string;
  snippet: string;
  timeText: string;
  fullTimeText: string;
  receivedAtUnixMs?: number;
  unread: boolean;
  starred: boolean;
  labels: string[];
  statusBadge?: string;
  aiSummarized?: boolean;
  snoozeUntil?: string;
  scheduledAt?: string;
  outboxError?: string;
  hasRemoteImages?: boolean;
  remoteImagesAllowed?: boolean;
  securityWarning?: {
    level: "danger" | "warning";
    title: string;
    detail: string;
    spf: string;
    dkim: string;
    dmarc: string;
  };
  meetingInvite?: MeetingInvite;
  otp?: MailOtp;
  attachments: AttachmentItem[];
  messages: ThreadMessage[];
  rawHeaders?: string;
}

export interface MailOtp {
  code: string;
  issuer: string;
  expiresMinutes?: number;
  expiresAtUnixMs: number;
  confidence: number;
  source: "clairic" | "local";
  extractedAtMs: number;
}
