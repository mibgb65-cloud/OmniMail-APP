import { t } from "../../../i18n";
import type {
  Task,
  Run,
} from "../../../../bindings/omnimail/internal/automation/models";
export type { Task, Run };

export const schedules = ["daily", "weekdays", "weekly", "once"] as const;

export function newTask(
  template?: "mail" | "brief",
  sender = "",
  accountId = "",
): Task {
  const tomorrow = new Date();
  tomorrow.setDate(tomorrow.getDate() + 1);
  return {
    id: "",
    revision: 0,
    proposedBy: "",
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

export function taskSummary(task: Task) {
  switch (task.cadence) {
    case "mail":
      return [t("automation.whenMail", { sender: task.sender }), task.subject]
        .filter(Boolean)
        .join(" · ");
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
    case "timeout":
    case "missing":
    case "login":
    case "changed":
      return t(`automation.${run.reason}`);
    case "source":
      return t("automation.unavailable");
  }
  switch (run.status) {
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
