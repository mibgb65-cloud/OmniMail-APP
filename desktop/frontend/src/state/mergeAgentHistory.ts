import { agentApi } from "../services/backendClient";
import type {
  AgentEngineId,
  AgentTurn,
  AgentTurnDeltaEvent,
} from "../types/agent";
import { AGENT_EVENT_TURN_DELTA, onAgentEvent } from "./agentEventDispatch";
import { applyTurnDeltaToTurns } from "./agentTurnMerge";
import { compareOmniOrder, isOmniProgressOnly } from "./omniOrder";

// 未加载的消息不会插入正在显示的列表。只在读取这页期间收集清除事件，
// 避免已读出的旧页在返回时重新显示刚被清除的记忆和操作卡。
export async function loadAgentHistory(
  profileId: string,
  sessionId: string,
  engine: AgentEngineId,
  beforeId?: string,
) {
  if (engine !== "omni") return agentApi.getSessionTurns(sessionId, engine);
  const updates = new Map<string, AgentTurnDeltaEvent>();
  const off = onAgentEvent<AgentTurnDeltaEvent>(
    AGENT_EVENT_TURN_DELTA,
    (ev) => {
      if (
        ev.profileId !== profileId ||
        ev.sessionId !== sessionId ||
        !isOmniProgressOnly(ev)
      )
        return;
      const previous = updates.get(ev.turnId);
      if (compareOmniOrder(ev.progress?.omni, previous?.progress?.omni) > 0)
        updates.set(ev.turnId, ev);
    },
  );
  try {
    const page = beforeId
      ? await agentApi.getSessionTurns(sessionId, engine, beforeId)
      : await agentApi.getSessionTurns(sessionId, engine);
    if (!updates.size) return page;
    return page.map((turn) => {
      const update = updates.get(turn.id);
      return update ? applyTurnDeltaToTurns([turn], update)[0] : turn;
    });
  } finally {
    off();
  }
}

// 早到的快照可能只有助手消息。保留历史中的用户消息，并按序号选择最新进度。
export function mergeAgentHistory(history: AgentTurn[], current: AgentTurn[]) {
  // 重新打开时只取最新一页。已向上翻过的记录按原顺序留在这一页之前。
  const first = history[0];
  const start = first?.hasEarlier
    ? current.findIndex((turn) => turn.id === first.id)
    : 0;
  const earlier = start > 0 ? current.slice(0, start) : [];
  const recent =
    start < 0
      ? current.filter(
          (turn) =>
            turn.createdAt > first.createdAt || turn.status === "running",
        )
      : current.slice(start);
  const existing = new Map(recent.map((turn) => [turn.id, turn]));
  const merged = history.map((saved) => {
    const live = existing.get(saved.id);
    existing.delete(saved.id);
    if (!live) return saved;
    if (saved.progress?.omni) {
      if (live.status === "cancelled" && saved.status === "running")
        return live;
      return compareOmniOrder(live.progress?.omni, saved.progress.omni) > 0
        ? live
        : saved;
    }
    return saved.status === "running"
      ? live
      : {
          ...saved,
          progress: saved.progress ?? live.progress,
          errorMessage: live.errorMessage,
          durationMs: live.durationMs,
        };
  });
  if (earlier.length) merged[0] = { ...merged[0], hasEarlier: false };
  return [...earlier, ...merged, ...existing.values()];
}
