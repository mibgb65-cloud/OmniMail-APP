import { t, type Messages } from "../../../i18n";
import type {
  Action,
  Workflow,
} from "../../../../bindings/omnimail/internal/automation/models";
import type { MailSearchQuery } from "../../../../bindings/omnimail/internal/search/models";
import { cleanNode, validNodes, nodeCount } from "../../conditions/normalize";
import type { Task } from "./tasks";
import { leaf, type Scope } from "../../conditions/fields";
import {
  allowSemantic,
  canEditAccounts,
  canBatch,
  category,
  counted,
  intervals,
  isMail,
  targets,
  workflowFor,
} from "./events";
export type { Action, Workflow };
export type ActionName = keyof Messages["workflowActions"];
export type Seed = {
  ruleId?: string;
  view?: MailSearchQuery;
  manual?: boolean;
  reviewId?: string;
  linked?: { profileId: string; task: Task };
};
export type EditWorkflow = {
  w: Workflow;
  change: (fields: Partial<Workflow>) => void;
};

export function scopeOf(w: Workflow): Scope {
  if (isMail(w)) return "mail";
  if (w.event === "library_changed") return "library";
  const group = category(w.event);
  if (group === "contacts" || group === "calendar") return group;
  return group === "send" ? "draft" : "system";
}

export function editable(task: Task): Task & { workflow: Workflow } {
  const workflow =
    task.workflow ??
    workflowFor(task.cadence === "mail" ? "received" : "schedule");
  const nodes = workflow.conditions?.map(cleanNode) ?? [];
  if (!task.workflow && task.cadence === "mail") {
    nodes.push({ ...leaf("sender_email"), value: task.sender });
    if (task.subject) nodes.push({ ...leaf(), value: task.subject });
    workflow.accounts = task.accountId ? [task.accountId] : [];
  }
  return {
    ...task,
    enabled: task.edit?.enabled ?? (task.proposedBy ? true : task.enabled),
    workflow: {
      ...workflow,
      conditions: nodes,
      exclude: workflow.exclude?.map(cleanNode) ?? [],
    },
  };
}
export function actionTypes(w: Workflow): ActionName[] {
  if (w.event === "before_send") return ["warn", "confirm", "block"];
  const items: ActionName[] = ["notify", "todo"];
  if (isMail(w) && !["scheduled", "send_failed"].includes(w.event)) {
    items.push(
      "read",
      "unread",
      "star",
      "unstar",
      "add_label",
      "remove_label",
      "move",
      "archive",
    );
    if (!["sent", "replied", "await_reply"].includes(w.event))
      items.push("remind");
  }
  return items;
}
export function changeEvent(w: Workflow, event: string): Workflow {
  if (event === w.event) return w;
  const next = workflowFor(event);
  if (
    event === "schedule" &&
    isMail(w) &&
    (w.conditions?.length ||
      w.exclude?.length ||
      w.view ||
      w.accounts?.length ||
      w.actions?.some((a) => !["notify", "todo", "agent"].includes(a.type)))
  )
    next.filterMail = true;
  if (canEditAccounts(next)) next.accounts = w.accounts;
  if (
    scopeOf(w) === scopeOf(next) &&
    (event !== "schedule" || next.filterMail)
  ) {
    next.mode = w.mode;
    next.conditions = w.conditions;
    next.exclude = w.exclude;
    next.skipAutomatic = event === "automated" ? false : w.skipAutomatic;
    next.view = w.view;
    next.oncePerMail = w.oncePerMail;
    if (canBatch(next)) next.batch = w.batch;
    if (allowSemantic(next)) next.semantic = w.semantic;
  }
  if (event === "before_send" || w.event === "before_send") return next;
  next.delay = w.delay;
  const types = actionTypes(next);
  const actions = w.actions?.filter(
    (a) => a.type === "agent" || types.some((n) => n === a.type),
  );
  next.actions = actions?.length ? actions : [{ type: "notify" }];
  return next;
}
export function validateWorkflow(w: Workflow) {
  if (targets[w.event] && !w.target) return t("workflow.needTarget");
  if (w.event === "matched" && !w.conditions?.length)
    return t("workflow.needConditions");
  if (
    nodeCount(w.conditions ?? [], true) + nodeCount(w.exclude ?? [], true) >
    64
  )
    return t("conditionUi.tooMany");
  if (!validNodes(w.conditions ?? []) || !validNodes(w.exclude ?? []))
    return t("conditionUi.empty");
  const valid = (n: number | undefined, max: number) =>
    Number.isInteger(n) && Boolean(n && n > 0 && n <= max);
  if (
    (intervals.includes(w.event) &&
      !(valid(w.minutes, 525600) || valid(w.workdays, 365))) ||
    (counted.includes(w.event) &&
      !valid(
        w.count,
        ["threshold", "sync_error"].includes(w.event) ? 10000 : 64,
      )) ||
    (w.delay !== undefined && !valid(w.delay, 525600)) ||
    (w.batch !== undefined && !valid(w.batch, 10080)) ||
    w.actions?.some(
      (a) =>
        (a.type === "remind" && !valid(a.days, 365)) ||
        (a.type === "todo" &&
          a.days !== undefined &&
          a.days !== 0 &&
          !valid(a.days, 365)),
    )
  )
    return t("workflow.minCount");
  if (
    !w.actions?.length ||
    w.actions?.some(
      (a) =>
        [
          "confirm",
          "warn",
          "block",
          "todo",
          "move",
          "add_label",
          "remove_label",
        ].includes(a.type) && !a.target?.trim(),
    )
  )
    return t("workflow.needAction");
  if (w.semantic !== undefined && !w.semantic.trim())
    return t("workflow.needSemantic");
  if (w.semantic && !allowSemantic(w)) return t("workflow.semanticEngine");
  return "";
}
export function actionLabel(type: string) {
  return t(`workflowActions.${type as ActionName}`);
}
