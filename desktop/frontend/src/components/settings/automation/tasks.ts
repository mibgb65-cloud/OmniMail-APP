import { eventName, workflowFor } from "./events";
import { validateWorkflow } from "./workflow";
import { t, type TranslationKey } from "../../../i18n";
import type {
  Task,
  Run,
} from "../../../../bindings/omnimail/internal/automation/models";
export type { Task, Run };

export const commandLabels: Record<string, TranslationKey> = {
  pause: "automation.pauseTask",
  resume: "automation.resumeTask",
  archive: "automation.archiveTask",
  restore: "automation.restoreTask",
  run: "automation.runNow",
  trial: "automation.trial",
  retry: "automation.retryRun",
  cancel: "workflow.stopPending",
};

export const schedules = [
  "daily",
  "weekdays",
  "weekly",
  "monthly",
  "interval",
  "once",
] as const;

export function newTask(
  template?: "mail" | "brief",
  sender = "",
  accountId = "",
): Task {
  const tomorrow = new Date();
  tomorrow.setDate(tomorrow.getDate() + 1);
  return {
    workflow: !template ? workflowFor("received") : undefined,
    id: "",
    revision: 0,
    proposedBy: "",
    options: { access: "read" },
    enabled: true,
    nextAt: 0,
    name:
      template === "mail"
        ? t("automation.reply")
        : template
          ? t("automation.brief")
          : "",
    prompt:
      template === "mail"
        ? t("automation.replyPrompt")
        : template
          ? t("automation.promptTime")
          : "",
    cadence: template === "mail" ? "mail" : template ? "weekdays" : "daily",
    localTime: "09:00",
    localDate: tomorrow.toLocaleDateString("sv-SE"),
    weekday: 1,
    sender,
    accountId,
    subject: "",
  };
}

export function validateTask(task: Task) {
  if (task.workflow) {
    const issue = validateWorkflow(task.workflow);
    if (issue || task.workflow.event !== "schedule") return issue;
    if (task.cadence === "interval") {
      const n = task.workflow.interval ?? 0;
      return Number.isInteger(n) && n > 0 && n <= 525600
        ? ""
        : t("workflow.minCount");
    }
  }
  if (task.cadence === "mail") {
    if (!/^[^\s@<>]+@[^\s@<>]+$/.test(task.sender.trim()))
      return t("automation.senderError");
    return "";
  }
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(task.localTime))
    return t("automation.timeError");
  if (
    task.cadence === "once" &&
    task.enabled &&
    !(Date.parse(task.localDate + "T" + task.localTime) > Date.now())
  )
    return t("automation.dateError");
  return "";
}

export function onceEnded(task: Task, loadedAt: number) {
  return (
    task.cadence === "once" &&
    !task.enabled &&
    Date.parse(task.localDate + "T" + task.localTime) <= loadedAt
  );
}

export function taskSummary(task: Task) {
  if (task.workflow && task.workflow.event !== "schedule")
    return eventName(task.workflow.event);
  if (task.cadence === "mail")
    return [t("automation.whenMail", { sender: task.sender }), task.subject]
      .filter(Boolean)
      .join(" · ");
  return scheduleSummary(task);
}

export function scheduleSummary(
  task: Pick<Task, "cadence" | "localTime" | "localDate" | "weekday"> & {
    workflow?: { interval?: number; monthDay?: number } | null;
  },
) {
  switch (task.cadence) {
    case "interval":
      return t("workflow.intervalSummary", {
        count: task.workflow?.interval ?? 60,
      });
    case "monthly": {
      const day = task.workflow?.monthDay ?? 1;
      return [
        day < 0
          ? t(day === -1 ? "workflow.lastDay" : "workflow.lastWeekday")
          : t("workflow.dayOfMonth", { day }),
        task.localTime,
      ].join(" ");
    }
    case "weekly":
      return [
        t("automation.weekly"),
        t("automation.week").split(",")[task.weekday],
        task.localTime,
      ].join(" ");
    case "once":
      return task.localDate + " " + task.localTime;
    default:
      return (
        t(
          task.cadence === "weekdays"
            ? "automation.weekdays"
            : "automation.daily",
        ) +
        " " +
        task.localTime
      );
  }
}

export function runState(run: Run) {
  switch (run.reason) {
    case "delivery":
      return t("automation.delivery");
    case "semantic":
      return t("workflow.excluded");
    case "action":
      return t("workflow.failedAction");
    case "timeout":
    case "missing":
    case "login":
    case "changed":
      return t(`automation.${run.reason}`);
    case "source":
      return t("automation.unavailable");
  }
  switch (run.status) {
    case "waiting_input":
    case "waiting_permission":
      return t("omni.waiting");
    case "delayed":
      return t("workflow.delayed", {
        when: new Date(run.due).toLocaleString(),
      });
    case "applying":
    case "skipped":
    case "cancelled":
      return t(`workflow.${run.status}`);
    case "queued":
    case "running":
    case "completed":
    case "interrupted":
      return t(`automation.${run.status}`);
    default:
      return t("automation.failed");
  }
}

export function localTimestamp(ms: number, lang: string) {
  return new Date(ms).toLocaleString(lang, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
}
