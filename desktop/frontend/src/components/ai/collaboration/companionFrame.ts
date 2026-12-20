import type {
  CompanionFrame,
  CompanionStep,
} from "../../../../bindings/omnimail/models";
import type { LocalCliEngineId } from "../../../types/agent";
import { taskStatus, type Activity } from "./activity";
import type { useCompanion } from "./useCompanion";

export type CompanionView = CompanionFrame & { engine: LocalCliEngineId };
export type CompanionProps = {
  view: CompanionView;
  act: (action: string, callId?: string) => void;
};
export type CompanionState = ReturnType<typeof useCompanion>;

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
  engine: LocalCliEngineId,
  theme: string,
  language: string,
  profileId: string,
  stopping: boolean,
): CompanionView | null {
  const { turn, run, latest, step, expanded, steps, waiting } = state;
  if (!turn) return null;
  const running = turn.status === "running";
  const awaiting = running && (waiting || !!turn.progress?.requestId);
  const result = turn.status === "completed" && !!turn.content.trim();
  const selected = result && !state.pinned ? undefined : step;
  const message =
    turn.status === "failed"
      ? turn.errorMessage
      : !selected
        ? turn.content || turn.progress?.explanation
        : undefined;
  return {
    profileId,
    sessionId: turn.sessionId,
    turnId: turn.id,
    engine: run?.turnId === turn.id ? run.engine : engine,
    language,
    theme,
    expanded,
    label: taskStatus(turn, waiting, latest).slice(0, 256),
    state: awaiting ? "waiting" : turn.status,
    message:
      expanded && message
        ? message.slice(0, 640) + (message.length > 640 ? "…" : "")
        : undefined,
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
