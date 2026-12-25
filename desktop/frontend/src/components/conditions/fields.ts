import { t, type Messages } from "../../i18n";
import type { Condition } from "../../../bindings/omnimail/internal/conditions/models";
export type { Condition };
export type Field = keyof Messages["conditionFields"];
export type Operator = keyof Messages["operators"];
export type Mode = "AND" | "OR";
export type Scope =
  "inbox" | "mail" | "draft" | "calendar" | "contacts" | "library" | "system";
const people: Field[] = [
  "sender_email",
  "sender_domain",
  "sender",
  "contact",
  "company",
  "contact_group",
  "vip",
];
const addresses: Field[] = [
  "recipient",
  "to",
  "cc",
  "recipient_group",
  "participant_count",
];
const files: Field[] = [
  "has_attachment",
  "attachment_name",
  "attachment_ext",
  "attachment_count",
  "attachment_size",
];
const time: Field[] = ["weekday", "hour", "when"];
const content: Field[] = [
  "subject",
  "body",
  "language",
  "reply",
  "forward",
  "invitation",
];
const inbox: Field[] = [
  ...people,
  ...addresses,
  "direct",
  "cc_only",
  ...content,
  ...files,
  "kind",
  "automated",
  ...time,
  "account",
];
export const fields: Record<Scope, Field[]> = {
  inbox,
  mail: [
    ...inbox,
    "bcc",
    "folder",
    "label",
    "rule",
    "unread",
    "starred",
    "answered",
    "waiting",
    "snoozed",
    "smart_filed",
    "first_contact",
    "keyword",
    "thread_count",
    "age_hours",
    "size",
    "date_ms",
    "direction",
    "suspicious",
    "security",
    "conflict",
    "organizer",
    "attendee",
    "rsvp",
  ],
  draft: [
    ...addresses,
    "bcc",
    ...content,
    ...files,
    "draft_mode",
    ...time,
    "account",
  ],
  calendar: [
    "title",
    "organizer",
    "attendee",
    "participant_count",
    "rsvp",
    "completed",
    ...time,
    "account",
  ],
  contacts: [...people, ...time, "account"],
  library: ["attachment_name", "attachment_ext", "changed_value", ...time],
  system: time,
};
export function fieldName(field: string) {
  return t(`conditionFields.${field as Field}`);
}
export function operatorName(operator: string) {
  return t(`operators.${operator as Operator}`);
}
export const flags = [
  "unread",
  "starred",
  "answered",
  "waiting",
  "snoozed",
  "suspicious",
  "completed",
  "conflict",
  "first_contact",
  "smart_filed",
  "has_attachment",
  "vip",
  "direct",
  "cc_only",
  "automated",
  "reply",
  "forward",
  "invitation",
];
export const numbers = [
  "hour",
  "participant_count",
  "attachment_count",
  "attachment_size",
  "thread_count",
  "size",
  "age_hours",
  "date_ms",
];
const keys = [
  "account",
  "contact",
  "folder",
  "rule",
  "label",
  "contact_group",
  "recipient_group",
  "when",
  "weekday",
  "kind",
  "draft_mode",
  "rsvp",
  "direction",
  "changed_value",
  "security",
];
export function operators(field: string): Operator[] {
  if (flags.includes(field)) return ["equals"];
  if (keys.includes(field)) return ["equals", "not_equals"];
  if (numbers.includes(field))
    return ["gte", "lte", "equals", "gt", "lt", "not_equals"];
  if (["sender_email", "sender_domain", "attachment_ext"].includes(field))
    return ["equals", "not_equals", "in", "not_in", "ends_with", "regex"];
  return [
    "contains",
    "not_contains",
    "equals",
    "not_equals",
    "starts_with",
    "ends_with",
    "contains_any",
    "in",
    "not_in",
    "regex",
  ];
}
export function leaf(field: string = "subject", old?: Condition): Condition {
  let value = "";
  if (flags.includes(field)) value = "true";
  if (field === "sender_domain" && old?.field === "sender_email")
    value = old.value.split("@")[1] ?? "";
  return { field, operator: operators(field)[0], value };
}
