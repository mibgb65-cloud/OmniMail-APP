import type { readerRecipients as zhReaderRecipients } from "../zh/readerRecipients.ts";

export const readerRecipients = {
  bccPrefix: "Bcc: {bcc}",
  expandRecipientsCount: "+{count} more",
  recipientCountBadge: "+{count}",
  collapseRecipients: "Collapse",
  headerFromLabel: "From",
  headerToLabel: "To",
  headerCcLabel: "Cc",
  headerBccLabel: "Bcc",
  headerSecurityLabel: "Security",
  tlsVerifiedValue: "TLS 1.3 · SPF PASS · DKIM PASS · DMARC PASS",
  recipientsScrollAria: "Recipients and message header details",
  quickReplyTargetLabel: "Reply to",
  quickReplyTargetReplyToBadge: "Reply-To",
  quickReplyTargetEditedBadge: "Edited",
  quickReplyEditTargetBtn: "Edit",
  quickReplyEditTargetAria: "Edit quick reply recipients",
  quickReplyTargetInputAria: "Quick reply recipient email",
  quickReplyTargetPlaceholder: "Enter valid email addresses, comma-separated…",
  quickReplyTargetConfirm: "Apply",
  quickReplyTargetCancel: "Cancel",
  quickReplyTargetReset: "Reset",
  quickReplyMissingTargetWarn:
    "No valid reply address found on this message. Enter a recipient or open the full composer.",
  quickReplyInvalidTargetWarn:
    "Invalid recipient address — fix before sending: {invalid}",
  quickReplyFillRecipientBtn: "Add recipient",
  quickReplyOpenFullBtn: "Full reply",
} satisfies typeof zhReaderRecipients;
