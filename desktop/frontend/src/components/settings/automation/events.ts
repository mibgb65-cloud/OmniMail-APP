import { t } from "../../../i18n";
import { categories, events, type EventName } from "./eventCatalog";
export { categories, events, type Category } from "./eventCatalog";
import type { Workflow } from "../../../../bindings/omnimail/internal/automation/models";

export function category(event: string) {
  return (
    categories.find((group) => events[group].some((name) => name === event)) ??
    "mail"
  );
}
export function eventName(event: string) {
  return t(`workflowEvents.${event as EventName}`);
}
export function isMail(w: Workflow) {
  if (w.event === "schedule") return Boolean(w.filterMail);
  if (
    ["before_send", "draft_created", "draft_idle", "library_changed"].includes(
      w.event,
    )
  )
    return false;
  return (
    ["mail", "send", "follow", "file"].includes(category(w.event)) ||
    [
      "manual",
      "external",
      "threshold",
      "first_domain",
      "contact_return",
      "invite",
      "conflict",
    ].includes(w.event)
  );
}
export function canTrial(w?: Workflow | null) {
  return (
    !w ||
    w.event === "schedule" ||
    (isMail(w) &&
      ![
        "external",
        "scheduled",
        "send_failed",
        "downloaded",
        "threshold",
        "thread_burst",
        "repeated_sender",
      ].includes(w.event))
  );
}
export const intervals = [
  "await_me",
  "await_reply",
  "still_unread",
  "draft_idle",
  "thread_return",
  "thread_burst",
  "repeated_sender",
  "contact_return",
  "contact_idle",
  "meeting_before",
  "todo_due",
];
export const counted = [
  "threshold",
  "thread_burst",
  "repeated_sender",
  "sync_error",
];
export const targets: Record<
  string,
  "rule" | "folder" | "label" | "contactGroup" | "sourceTask" | "client"
> = {
  rule_hit: "rule",
  folder_enter: "folder",
  folder_leave: "folder",
  label_add: "label",
  label_remove: "label",
  group_join: "contactGroup",
  group_leave: "contactGroup",
  task_completed: "sourceTask",
  task_failed: "sourceTask",
  task_waiting: "sourceTask",
  external: "client",
};
export function canEditAccounts(w: Workflow) {
  return (
    isMail(w) ||
    category(w.event) === "contacts" ||
    category(w.event) === "send" ||
    category(w.event) === "calendar" ||
    w.event.startsWith("sync_") ||
    w.event.startsWith("approval_")
  );
}
export function canBatch(w: Workflow) {
  return (
    isMail(w) &&
    ![
      "scheduled",
      "send_failed",
      "downloaded",
      "reminder_due",
      "thread_burst",
      "repeated_sender",
      "manual",
      "external",
      "threshold",
      "schedule",
    ].includes(w.event)
  );
}
export function allowSemantic(w: Workflow) {
  return (
    isMail(w) &&
    w.batch === undefined &&
    !w.filterMail &&
    ![
      "threshold",
      "repeated_sender",
      "thread_burst",
      "scheduled",
      "send_failed",
    ].includes(w.event)
  );
}
export function workflowFor(event: string): Workflow {
  return {
    event,
    mode: "AND",
    conditions: [],
    actions:
      event === "before_send"
        ? [{ type: "confirm", target: "" }]
        : [{ type: "agent" }],
    minutes: intervals.includes(event)
      ? ["meeting_before", "todo_due", "thread_burst"].includes(event)
        ? 30
        : 1440
      : undefined,
    count: counted.includes(event) ? 3 : undefined,
    target: event === "similar_file" ? "name" : undefined,
    monthDay: event === "schedule" ? 1 : undefined,
    interval: event === "schedule" ? 60 : undefined,
  };
}
