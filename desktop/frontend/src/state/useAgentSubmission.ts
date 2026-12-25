import {
  useState,
  type Dispatch,
  type SetStateAction,
  useCallback,
  useLayoutEffect,
  useRef,
} from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
import { t } from "../i18n";
import { isMailTool } from "../services/agentMcpApi";
import type { AgentConfigDeps } from "./useAgentConfigActions";
import type { AgentTurn, OmniApprovalMode } from "../types/agent";
import type { RunningTurnRef } from "./useAgentTurnStreamEvents";

export type Turns = Record<string, AgentTurn[]>;

export function submissionOptions(
  engine: string,
  queued?: {
    id?: string;
    includeChat?: boolean;
    approvalMode?: OmniApprovalMode;
  },
) {
  if (engine !== "omni") return {};
  return {
    submissionId: queued?.id ?? crypto.randomUUID(),
    includeChat: queued?.includeChat,
    approvalMode: queued?.approvalMode ?? ("manual" as const),
  };
}

// 仅在当前解锁周期记住各会话的选择。新会话首次提交后再关联后端分配的编号。
function useOmniApproval(profile: string, session: string) {
  const [owner, setOwner] = useState(profile);
  const [modes, setModes] = useState<Record<string, OmniApprovalMode>>({});
  if (owner !== profile) {
    setOwner(profile);
    setModes({});
  }
  const set = (mode: OmniApprovalMode) =>
    setModes((prev) => ({ ...prev, [session]: mode }));
  const bind = useCallback((id: string, submitted?: OmniApprovalMode) => {
    setModes((prev) => {
      const { "": selected, ...other } = prev;
      if (!selected) return prev;
      return { ...other, [id]: submitted ?? "manual" };
    });
  }, []);
  return { approval: { mode: modes[session] ?? "manual", set }, bind };
}

export function runningRefFor(
  sessionId: string,
  turn: AgentTurn,
  engine: RunningTurnRef["engine"],
): RunningTurnRef | null {
  if (turn.status !== "running") return null;
  return { sessionId, turnId: turn.id, engine };
}

// 已合并的消息带有最新序号。旧事件不能把完成的任务重新标记为运行中。
export function useRunningTurn(turns: Turns, omniSession: string) {
  const [reported, setRunning] = useState<RunningTurnRef | null>(null);
  if (reported && reported.engine !== "omni")
    return [reported, setRunning] as const;
  const last = turns[omniSession]?.at(-1);
  if (last?.status === "running" && last.progress?.omni) {
    return [runningRefFor(omniSession, last, "omni"), setRunning] as const;
  }
  const known =
    reported &&
    turns[reported.sessionId]?.find((item) => item.id === reported.turnId);
  return [
    known && known.status !== "running" ? null : reported,
    setRunning,
  ] as const;
}

export function useAgentSubmission(
  owner: { profile: string },
  session: string,
  clearTurnPermissions: (id: string) => void,
) {
  // 解锁同一工作空间后编号相同。按本次解锁的对象身份隔离尚未返回的请求。
  const ownerRef = useRef(owner);
  const submissionRef = useRef<Map<string, string> | null>(null);
  useLayoutEffect(() => {
    ownerRef.current = owner;
    submissionRef.current = null;
  }, [owner]);
  const active = useCallback(
    () => !!owner.profile && ownerRef.current === owner,
    [owner],
  );
  // Wails 可能先投递终态事件，再返回提交结果。仅在提交期间记录这些事件。
  const handleDone = useCallback(
    (id: string, remote?: string) => {
      submissionRef.current?.set(id, remote ?? "");
      clearTurnPermissions(id);
    },
    [clearTurnPermissions],
  );

  const { approval, bind } = useOmniApproval(owner.profile, session || "");
  return { submissionRef, active, handleDone, approval, bind };
}

export function hasLiveMcp(
  runningTurn: RunningTurnRef | null,
  turnsBySession: Turns,
) {
  const liveTurn =
    runningTurn &&
    turnsBySession[runningTurn.sessionId]?.find(
      (turn) => turn.id === runningTurn.turnId,
    );
  if (
    runningTurn?.engine === "omni" ||
    !liveTurn ||
    liveTurn.status !== "running"
  )
    return false;
  const status = liveTurn.progress?.mcpStatus;
  if (status || runningTurn?.engine === "codex") return status === "ready";
  return liveTurn.toolTraces.some(
    (trace) => trace.status === "allowed" && isMailTool(trace.toolName),
  );
}

export function useCancelTurn(
  active: () => boolean,
  running: RunningTurnRef | null,
  setRunning: Dispatch<SetStateAction<RunningTurnRef | null>>,
  setTurns: Dispatch<SetStateAction<Turns>>,
  clear: (id: string) => void,
  pushToast: AgentConfigDeps["pushToast"],
) {
  return useCallback(async () => {
    if (!running || !active()) return;
    const { sessionId, turnId } = running;
    try {
      await agentApi.cancelTurn(turnId);
      if (!active()) return;
      clear(turnId);
      const omni = running.engine === "omni";
      const stopped = t("agentCopilot.turnInterruptedTag");
      setTurns((prev) => {
        const turns = prev[sessionId];
        if (!turns) return prev;
        return {
          ...prev,
          [sessionId]: turns.map((turn) =>
            turn.id === turnId && turn.status === "running"
              ? {
                  ...turn,
                  content: omni ? stopped : turn.content,
                  status: omni
                    ? ("cancelled" as const)
                    : ("interrupted" as const),
                }
              : turn,
          ),
        };
      });
      setRunning((current) => (current?.turnId === turnId ? null : current));
    } catch (error) {
      if (active())
        pushToast({ tone: "danger", title: parseBackendError(error).message });
    }
  }, [active, running, setRunning, setTurns, clear, pushToast]);
}
