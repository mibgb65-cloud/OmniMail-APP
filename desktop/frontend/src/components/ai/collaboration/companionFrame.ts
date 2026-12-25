import type {
  CompanionFrame,
  CompanionStep,
} from "../../../../bindings/omnimail/models";
import type { AgentEngineId } from "../../../types/agent";
import { localizeBuiltinText, normalizeLanguage } from "../../../i18n";
import { taskStatus, type Activity } from "./activity";
import type { useCompanion } from "./useCompanion";

export type CompanionView = CompanionFrame & { engine: AgentEngineId };
export type CompanionProps = {
  view: CompanionView;
  act: (action: string, callId?: string) => void;
};
export type CompanionState = ReturnType<typeof useCompanion>;

function messagePreview(message: string, streaming: boolean) {
  if (message.length <= 640) return message;
  const chars = Array.from(message);
  if (chars.length <= 640) return message;
  return streaming
    ? "…" + chars.slice(-640).join("")
    : chars.slice(0, 640).join("") + "…";
}

function displayStep(step: Activity, current: boolean): CompanionStep {
  const { callId, tool, title, status, errorCode, count } = step;
  return {
    callId,
    tool,
    title,
    status,
    errorCode,
    count,
    preview: current ? step.preview : undefined,
    image: current ? step.image : undefined,
  };
}

export function companionFrame(
  state: CompanionState,
  engine: AgentEngineId,
  theme: string,
  language: string,
  profileId: string,
  stopping: boolean,
): CompanionView | null {
  const { turn, run, latest, step, expanded, steps, waiting } = state;
  if (!turn) return null;
  const running = turn.status === "running";
  const awaiting =
    !!turn.progress?.omni?.waiting ||
    (running && (waiting || !!turn.progress?.requestId));
  const streaming = running && !!turn.progress?.omni?.streamSeq;
  const result =
    (turn.status === "completed" || streaming) && !!turn.content.trim();
  const selected = result && !state.pinned ? undefined : step;
  const text =
    turn.status === "failed"
      ? turn.errorMessage || turn.content
      : !selected
        ? turn.content || turn.progress?.explanation
        : undefined;
  const message =
    text && turn.progress?.omni && !running && turn.status !== "completed"
      ? localizeBuiltinText(text, normalizeLanguage(language))
      : text;
  return {
    profileId,
    sessionId: turn.sessionId,
    turnId: turn.id,
    engine: run?.turnId === turn.id ? run.engine : engine,
    language,
    theme,
    expanded,
    label: taskStatus(turn, waiting, latest).slice(0, 256),
    state: awaiting
      ? "waiting"
      : turn.status === "cancelled"
        ? "interrupted"
        : turn.status,
    message:
      expanded && message ? messagePreview(message, streaming) : undefined,
    canStop: running && run?.turnId === turn.id,
    stopping,
    canLocate: expanded && !!selected?.mailId,
    currentId: expanded ? (selected?.callId ?? "") : "",
    latestId: expanded && !result ? (latest?.callId ?? "") : "",
    steps: expanded
      ? steps.map((item) => displayStep(item, item === selected))
      : [],
  };
}
