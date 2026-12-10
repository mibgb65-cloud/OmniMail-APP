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
} satisfies typeof zhReaderRecipients;
