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
export function activityLabel(step: Pick<CompanionStep, "tool">) {
  const name = step.tool;
  if (name === "memory_search") return t("collab.memorySearch");
  return isMailTool(name) ? t(`agentTools.${name}`) : name;
}
export function activityIcon(
  step: Pick<CompanionStep, "tool" | "image">,
): IconName {
  if (step.image) return "image";
  if (!isMailTool(step.tool)) return "plug";
  if (step.tool === "search_messages") return "search";
  if (step.tool === "search_contacts") return "users";
  switch (toolGroups[step.tool]) {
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
  if (turn.status !== "running") return t(`collab.${turn.status}`);
  if (waiting || turn.progress?.requestId) return t("collab.waiting");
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
