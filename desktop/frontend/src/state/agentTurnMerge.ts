import type {
  AgentToolTraceEvent,
  AgentToolTraceItem,
  AgentTurn,
  AgentTurnDeltaEvent,
  LocalCliEngineId,
} from "../types/agent";
import type { AgentEngineId, AppSettings } from "../types/settings";
import { compareOmniOrder, isOmniProgressOnly } from "./omniOrder";

export function isLocalCliEngine(
  engine: AgentEngineId,
): engine is LocalCliEngineId {
  return (
    engine === "codex" ||
    engine === "codebuddy" ||
    engine === "claude" ||
    engine === "agy"
  );
}

export function resolvePreferredCliEngine(
  s: AppSettings,
  engines: ReadonlyArray<{
    id: AgentEngineId;
    preferred?: boolean;
    installed?: boolean;
    authenticated?: boolean;
  }>,
): AgentEngineId {
  if (
    s.agentActiveEngine === "omni" &&
    (s.agentEngineChosen || engines.some((e) => e.id === "omni" && e.preferred))
  )
    return "omni";
  if (isLocalCliEngine(s.agentActiveEngine)) return s.agentActiveEngine;
  const preferred = s.agentDefaultCliEngine ?? "codex";
  if (!engines.length || preferred !== "codex") return preferred;
  const prefStatus = engines.find((e) => e.id === preferred);
  if (prefStatus?.installed) return preferred;
  return (
    engines.find((e) => e.installed && e.authenticated)?.id ??
    engines.find((e) => e.installed)?.id ??
    preferred
  );
}

export function getSelectedEngineModel(
  s: AppSettings,
  engine: AgentEngineId,
): string {
  if (engine === "omni") return s.agentOmniModel?.trim() || s.aiModel;
  if (engine === "codex") return (s.agentCodexModel ?? "").trim();
  if (engine === "codebuddy") return (s.agentCodebuddyModel ?? "").trim();
  if (engine === "claude") return (s.agentClaudeModel ?? "").trim();
  return (s.agentAgyModel ?? "").trim();
}

export function engineDisplayLabel(engine: AgentEngineId): string {
  if (engine === "codex") return "Codex";
  if (engine === "codebuddy") return "WorkBuddy";
  if (engine === "claude") return "Claude";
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
    if (ev.progress?.omni) {
      if (compareOmniOrder(turn.progress?.omni, ev.progress.omni) >= 0)
        return turn;
      if (turn.status === "cancelled" && ev.status === "running") return turn;
    } else if (turn.status !== "running" && ev.status === "running")
      return turn;
    return {
      ...turn,
      toolTraces: ev.progress?.omni?.trace ?? turn.toolTraces,
      progress: ev.progress?.requestId
        ? { ...turn.progress, ...ev.progress, canSteer: false }
        : (ev.progress ?? turn.progress),
      content:
        ev.contentSnapshot ??
        (ev.contentDelta ? `${turn.content}${ev.contentDelta}` : turn.content),
      reasoningText: ev.reasoningDelta
        ? `${turn.reasoningText ?? ""}${ev.reasoningDelta}`
        : turn.reasoningText,
      status: ev.status || turn.status,
      durationMs: ev.durationMs ?? turn.durationMs,
      errorMessage: ev.errorMessage || turn.errorMessage,
    };
  });
  // 清除记忆时只更新已加载的历史，旧页的正文留到用户查看时再读。
  if (!found && isOmniProgressOnly(ev)) return turns;
  if (!found && ev.turnId) {
    next.push({
      id: ev.turnId,
      sessionId: ev.sessionId,
      role: "assistant",
      content: ev.contentSnapshot ?? ev.contentDelta ?? "",
      progress: ev.progress,
      reasoningText: ev.reasoningDelta ?? "",
      toolTraces: ev.progress?.omni?.trace ?? [],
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
    callId: ev.callId,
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
    const idx = traces.findIndex((t) =>
      item.callId
        ? t.callId === item.callId
        : !t.callId &&
          item.status !== "running" &&
          t.toolName === item.toolName &&
          t.status === "running",
    );
    if (idx < 0) traces.push(item);
    else if (item.status !== "running" || traces[idx].status === "running")
      traces[idx] = item;
    else return turn;
    return { ...turn, toolTraces: traces };
  });
}

// mergeSubmittedTurnPair 解决后端异步流式事件先于 sendTurn RPC 返回到达前端时的顺序与去重竞态，
// 防止同一轮 assistantTurn 被重复插入两次并收敛遗留 running 状态。
export function mergeSubmittedTurnPair(
  turns: AgentTurn[],
  userTurn: AgentTurn,
  assistantTurn: AgentTurn,
): { nextTurns: AgentTurn[]; effectiveAssistant: AgentTurn } {
  const event = turns.find((t) => t.id === assistantTurn.id);
  const early =
    compareOmniOrder(event?.progress?.omni, assistantTurn.progress?.omni) < 0
      ? undefined
      : event;
  const effectiveAssistant: AgentTurn = early
    ? {
        ...assistantTurn,
        progress: early.progress ?? assistantTurn.progress,
        content: early.progress?.omni
          ? early.content
          : early.content || assistantTurn.content,
        reasoningText: early.reasoningText || assistantTurn.reasoningText,
        toolTraces: early.toolTraces.length
          ? early.toolTraces
          : assistantTurn.toolTraces,
        status:
          early.status !== "running" ? early.status : assistantTurn.status,
        durationMs: early.durationMs ?? assistantTurn.durationMs,
        errorMessage: early.errorMessage || assistantTurn.errorMessage,
      }
    : assistantTurn;

  const cleaned = turns
    .filter((t) => t.id !== userTurn.id && t.id !== assistantTurn.id)
    .map((t) =>
      t.status === "running" ? { ...t, status: "interrupted" as const } : t,
    );

  return {
    nextTurns: [...cleaned, userTurn, effectiveAssistant],
    effectiveAssistant,
  };
}
