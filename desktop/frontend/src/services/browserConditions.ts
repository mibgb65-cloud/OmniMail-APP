import type { Condition } from "../../bindings/omnimail/internal/conditions/models";
import type { Workflow } from "../../bindings/omnimail/internal/automation/models";
import type { MailItem } from "../types/mail";

function valuesOf(mail: MailItem): Record<string, string[]> {
  const time = new Date(mail.receivedAtUnixMs ?? mail.fullTimeText);
  const sender = mail.senderName + " " + mail.senderEmail;
  const body =
    mail.messages.flatMap((m) => m.bodyParagraphs).join("\n") || mail.snippet;
  const att = mail.attachments;
  const address = (s: string) =>
    s.split(",").map((a) => a.trim().replace(/^.*<([^>]+)>$/, "$1"));
  const to = address(mail.recipients),
    cc = mail.cc ? address(mail.cc) : [];
  const hour = time.getHours();
  const period = [0, 6].includes(time.getDay())
    ? "weekend"
    : hour >= 9 && hour < 18
      ? "business"
      : "off_hours";
  return {
    account: [mail.accountId],
    sender_email: [mail.senderEmail],
    sender_domain: [mail.senderEmail.split("@")[1] ?? ""],
    sender: [sender],
    from: [sender],
    to,
    cc,
    recipient: [...to, ...cc],
    subject: [mail.subject],
    body: [body],
    folder: [mail.folder],
    label: mail.labels,
    starred: [String(mail.starred)],
    unread: [String(mail.unread)],
    snoozed: [String(mail.folder === "snoozed")],
    has_attachment: [String(att.length > 0)],
    attachment_count: [String(att.length)],
    attachment_name: att.map((a) => a.name),
    attachment_ext: att.map((a) => a.ext.replace(/^[.]/, "")),
    attachment_size: [
      String(att.reduce((sum, item) => sum + item.sizeBytes, 0)),
    ],
    invitation: [String(Boolean(mail.meetingInvite))],
    conflict: [String(mail.meetingInvite?.conflictStatus === "conflict")],
    rsvp: [mail.meetingInvite?.rsvp ?? ""],
    suspicious: [String(!!mail.securityWarning)],
    security: [mail.securityWarning?.level ?? ""],
    participant_count: [String(1 + to.length + cc.length)],
    thread_count: [String(mail.messages.length)],
    direction: [mail.folder === "sent" ? "out" : "in"],
    keyword: [
      [sender, mail.subject, body, ...att.map((a) => a.name)].join(" "),
    ],
    weekday: [String(time.getDay())],
    hour: [String(hour)],
    date_ms: [String(time.getTime())],
    when: [period],
    age_hours: [
      String(Math.max(0, Math.floor((Date.now() - time.getTime()) / 3600000))),
    ],
    reply: [String(/^re:/i.test(mail.subject))],
    forward: [String(/^fw(d)?:/i.test(mail.subject))],
  };
}
function compare(actual: string, op: string, value: string): boolean {
  switch (op) {
    case "equals":
      return actual === value;
    case "starts_with":
      return actual.startsWith(value);
    case "ends_with":
      return actual.endsWith(value);
    case "gt":
      return Number(actual) > Number(value);
    case "lt":
      return Number(actual) < Number(value);
    case "gte":
      return Number(actual) >= Number(value);
    case "lte":
      return Number(actual) <= Number(value);
    case "regex":
      try {
        return new RegExp(value, "iu").test(actual);
      } catch {
        return false;
      }
    case "in":
    case "contains_any":
      return value
        .split(/[,，;；\n]/)
        .some(
          (v) =>
            v.trim() &&
            compare(actual, op === "in" ? "equals" : "contains", v.trim()),
        );
    default:
      return actual.includes(value);
  }
}
export function matchesTree(mail: MailItem, nodes: Condition[], mode: string) {
  const values = valuesOf(mail);
  function match(c: Condition): boolean {
    if (c.mode) return Boolean(c.negate) !== group(c.children ?? [], c.mode);
    const list = values[c.field];
    if (!list) return false;
    let term = c.value.trim().toLowerCase();
    if (c.field === "sender_domain") term = term.replace(/^@/, "");
    if (c.field === "attachment_ext") term = term.replace(/^[.]/, "");
    if (c.field === "has_attachment" && !term) term = "true";
    let op = c.operator || "contains";
    if (
      op === "contains" &&
      [
        "sender_domain",
        "sender_email",
        "attachment_ext",
        "has_attachment",
      ].includes(c.field)
    )
      op = "equals";
    const negative = op.startsWith("not_") !== Boolean(c.negate);
    return (
      negative !==
      list.some((s) => compare(s.toLowerCase(), op.replace(/^not_/, ""), term))
    );
  }
  function group(items: Condition[], type: string): boolean {
    return type === "OR" ? items.some(match) : items.every(match);
  }
  return group(nodes, mode);
}
export function previewWorkflow(w: Workflow, mails: MailItem[]) {
  const matched = mails.filter((m) => {
    if (["trash", "spam", "drafts", "outbox", "scheduled"].includes(m.folder))
      return false;
    if (w.accounts?.length && !w.accounts.includes(m.accountId)) return false;
    if (
      (w.event === "folder_enter" && w.target !== m.folder) ||
      (w.event === "label_add" && !m.labels.includes(w.target ?? ""))
    )
      return false;
    if (
      (w.event === "received" && m.folder === "sent") ||
      (w.event === "sent" && m.folder !== "sent")
    )
      return false;
    if (
      (w.event === "attachment" && !m.attachments.length) ||
      (w.event === "many_files" && m.attachments.length < 2)
    )
      return false;
    if (w.event === "still_unread" && !m.unread) return false;
    return (
      (!w.conditions?.length || matchesTree(m, w.conditions, w.mode)) &&
      !matchesTree(m, w.exclude ?? [], "OR")
    );
  });
  return {
    hitCount: matched.length,
    samples: matched
      .slice(0, 5)
      .map(({ id, subject, senderEmail }) => ({ id, subject, senderEmail })),
  };
}
