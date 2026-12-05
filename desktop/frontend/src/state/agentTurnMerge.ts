import type {
  AgentToolTraceEvent,
  AgentToolTraceItem,
  AgentTurn,
  AgentTurnDeltaEvent,
  LocalCliEngineId,
} from "../types/agent";
import type { AgentEngineId } from "../types/settings";

export function isLocalCliEngine(
  engine: AgentEngineId,
): engine is LocalCliEngineId {
  return engine === "codex" || engine === "claude" || engine === "agy";
}

export function engineDisplayLabel(engine: AgentEngineId): string {
  if (engine === "codex") return "Codex";
  if (engine === "claude") return "Claude Code";
  if (engine === "agy") return "Antigravity";
  return "Omni AI";
}

export function applyTurnDeltaToTurns(
  turns: AgentTurn[],
  ev: AgentTurnDeltaEvent,
): AgentTurn[] {
  let found = false;
  const next = turns.map((turn) => {
    if (turn.id !== ev.turnId) return turn;
    found = true;
    return {
      ...turn,
      content: ev.contentDelta
        ? `${turn.content}${ev.contentDelta}`
        : turn.content,
      reasoningText: ev.reasoningDelta
        ? `${turn.reasoningText ?? ""}${ev.reasoningDelta}`
        : turn.reasoningText,
      status: ev.status || turn.status,
      durationMs: ev.durationMs ?? turn.durationMs,
      errorMessage: ev.errorMessage || turn.errorMessage,
    };
  });
  if (!found && ev.turnId) {
    next.push({
      id: ev.turnId,
      sessionId: ev.sessionId,
      role: "assistant",
      content: ev.contentDelta ?? "",
      reasoningText: ev.reasoningDelta ?? "",
      toolTraces: [],
      status: ev.status || "running",
      createdAt: Date.now(),
      durationMs: ev.durationMs,
      errorMessage: ev.errorMessage,
    });
  }
  return next;
}

export function applyToolTraceToTurns(
  turns: AgentTurn[],
  ev: AgentToolTraceEvent,
  fallbackTurnId?: string,
): AgentTurn[] {
  const targetTurnId = ev.turnId || fallbackTurnId;
  if (!targetTurnId) return turns;
  const item: AgentToolTraceItem = {
    toolName: ev.toolName,
    summary: ev.summary,
    status: ev.status,
    durationMs: ev.durationMs,
    draftId: ev.draftId,
    approvalId: ev.approvalId,
  };
  return turns.map((turn) => {
    if (turn.id !== targetTurnId) return turn;
    const traces = [...turn.toolTraces];
    const runningIdx = traces.findIndex(
      (t) => t.toolName === item.toolName && t.status === "running",
    );
    if (runningIdx >= 0 && item.status !== "running") {
      traces[runningIdx] = item;
    } else {
      traces.push(item);
    }
    return { ...turn, toolTraces: traces };
  });
}
