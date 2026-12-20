import { type Dispatch, type SetStateAction, useCallback, useRef } from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
import { isMailTool } from "../services/agentMcpApi";
import type { AgentConfigDeps } from "./useAgentConfigActions";
import type { AgentTurn } from "../types/agent";
import type { RunningTurnRef } from "./useAgentTurnStreamEvents";

// Wails 可能先投递终态事件，再返回提交结果。仅在提交期间记录这些事件。
export function useAgentSubmission(clearTurnPermissions: (id: string) => void) {
  const inFlightRef = useRef(false);
  const earlyDone = useRef(new Map<string, string>());
  const handleDone = useCallback(
    (id: string, remote?: string) => {
      if (inFlightRef.current) earlyDone.current.set(id, remote ?? "");
      clearTurnPermissions(id);
    },
    [clearTurnPermissions],
  );

  return { inFlightRef, earlyDone, handleDone };
}

export function hasLiveMcp(
  runningTurn: RunningTurnRef | null,
  turnsBySession: Record<string, AgentTurn[]>,
) {
  const liveTurn =
    runningTurn &&
    turnsBySession[runningTurn.sessionId]?.find(
      (turn) => turn.id === runningTurn.turnId,
    );
  if (!liveTurn || liveTurn.status !== "running") return false;
  const status = liveTurn.progress?.mcpStatus;
  if (status || runningTurn?.engine === "codex") return status === "ready";
  return liveTurn.toolTraces.some(
    (trace) => trace.status === "allowed" && isMailTool(trace.toolName),
  );
}

export function useCancelTurn(
  running: RunningTurnRef | null,
  setRunning: Dispatch<SetStateAction<RunningTurnRef | null>>,
  setTurns: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>,
  clear: (id: string) => void,
  pushToast: AgentConfigDeps["pushToast"],
) {
  return useCallback(async () => {
    if (!running) return;
    const { sessionId, turnId } = running;
    try {
      await agentApi.cancelTurn(turnId);
      clear(turnId);
      setTurns((prev) => {
        const turns = prev[sessionId];
        if (!turns) return prev;
        return {
          ...prev,
          [sessionId]: turns.map((turn) =>
            turn.id === turnId && turn.status === "running"
              ? { ...turn, status: "interrupted" as const }
              : turn,
          ),
        };
      });
      setRunning((current) => (current?.turnId === turnId ? null : current));
    } catch (error) {
      pushToast({ tone: "danger", title: parseBackendError(error).message });
    }
  }, [running, setRunning, setTurns, clear, pushToast]);
}
