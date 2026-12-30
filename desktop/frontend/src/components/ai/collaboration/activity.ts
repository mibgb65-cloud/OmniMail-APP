import type { CompanionStep } from "../../../../bindings/omnimail/models";
import { t } from "../../../i18n";
import type { AgentTurn } from "../../../types/agent";
import { isMailTool, toolGroups } from "../../../services/agentMcpApi";
import type { IconName } from "../../common/Icon";

export interface Activity extends CompanionStep {
  profileId: string;
  sessionId: string;
  turnId: string;
  startedAt: number;
  mailId?: string;
}
function workspaceToolName(name: string) {
  if (name === "search_mailbox") return "search_messages";
  if (name === "read_thread") return "get_thread";
  return name;
}

export function activityLabel(step: Pick<CompanionStep, "tool">) {
  const name = workspaceToolName(step.tool);
  const omniTool = (
    [
      "read_selected_mail",
      "find_free_slots",
      "request_input",
      "reply_preview",
      "calendar_preview",
      "automation_preview",
      "run_command",
      "invalid_call",
    ] as const
  ).find((tool) => tool === name);
  if (omniTool) return t(`omni.${omniTool}`);
  if (name === "memory_search") return t("collab.memorySearch");
  return isMailTool(name) ? t(`agentTools.${name}`) : name;
}
export function activityIcon(
  step: Pick<CompanionStep, "tool" | "image">,
): IconName {
  if (step.image) return "image";
  const name = workspaceToolName(step.tool);
  if (name === "read_selected_mail") return "mail";
  if (name === "run_command") return "command";
  if (!isMailTool(name)) return "plug";
  if (name === "search_messages") return "search";
  if (name === "search_contacts") return "users";
  switch (toolGroups[name]) {
    case "files":
      return "documentText";
    case "mail":
      return "mail";
    case "calendar":
      return "calendar";
    case "drafts":
      return "pen";
    case "conversations":
      return "chatBubble";
    case "outbox":
      return "send";
    default:
      return "workspace";
  }
}
export function mergeActivity(steps: Activity[], event: Activity) {
  const index = steps.findIndex((step) => step.callId === event.callId);
  if (index < 0) return [...steps, event].slice(-64);
  if (steps[index].status !== "running" && event.status === "running")
    return steps;
  const next = steps.slice();
  next[index] = { ...steps[index], ...event };
  return next;
}
export function stepStatus(step: CompanionStep) {
  if (step.status === "invalid" || step.tool === "invalid_call")
    return t("omni.invalidArguments");
  if (step.status === "running") return t("collab.running");
  if (step.status === "interrupted") return t("collab.interrupted");
  if (step.status === "denied" || step.status === "blocked_sensitive")
    return t("collab.stepFailed");
  if (step.status === "pending_approval") return t("collab.pending");
  if (step.status === "error" || step.errorCode) return t("collab.stepFailed");
  return step.count == null
    ? t("collab.done")
    : t("collab.count", { count: step.count });
}
export function taskStatus(turn: AgentTurn, waiting: boolean, step?: Activity) {
  if (turn.status === "waiting_input" || turn.status === "waiting_permission")
    return t("collab.waiting");
  if (turn.status === "cancelled") return t("collab.interrupted");
  if (turn.status !== "running") return t(`collab.${turn.status}`);
  if (waiting || turn.progress?.requestId) return t("collab.waiting");
  if (turn.progress?.omni?.activeTool)
    return activityLabel({ tool: turn.progress.omni.activeTool });
  if (step?.status === "running") return activityLabel(step);
  const plan = turn.progress?.plan?.find(
    (x) => x.status === "inProgress" || x.status === "in_progress",
  );
  if (plan) return plan.step;
  if (turn.content) return t("collab.answering");
  const stage = turn.progress?.connectionStage;
  if (
    !step &&
    (stage === "start" ||
      stage === "resume" ||
      stage === "tools" ||
      stage === "skill")
  )
    return t(`agentTools.${stage}`);
  return t("collab.thinking");
}
