import { useLayoutEffect, type Dispatch, type SetStateAction } from "react";
import type {
  AgentSession,
  AgentToolTraceEvent,
  AgentTurn,
  AgentTurnDeltaEvent,
  AgentEngineId,
} from "../types/agent";
import {
  AGENT_EVENT_TOOL_TRACE,
  AGENT_EVENT_AUTOMATION,
  AGENT_EVENT_TURN_DELTA,
  onAgentEvent,
} from "./agentEventDispatch";
import {
  applyToolTraceToTurns,
  applyTurnDeltaToTurns,
  isLocalCliEngine,
} from "./agentTurnMerge";
import { compareOmniOrder, type OmniOrder } from "./omniOrder";

export interface RunningTurnRef {
  turnId: string;
  sessionId: string;
  engine: AgentEngineId;
}

export const EMPTY_SESSIONS: Record<AgentEngineId, AgentSession[]> = {
  omni: [],
  codex: [],
  codebuddy: [],
  claude: [],
  agy: [],
};
export const EMPTY_IDS: Record<AgentEngineId, string> = {
  omni: "",
  codex: "",
  codebuddy: "",
  claude: "",
  agy: "",
};

export function useAgentTurnStreamEvents(params: {
  activeProfileId: string;
  runningRef: { readonly current: RunningTurnRef | null };
  setTurnsBySession: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>;
  setRunningTurn: Dispatch<SetStateAction<RunningTurnRef | null>>;
  onAuthExpired?: () => void;
  onTurnDone?: (turnId: string, remote?: string) => void;
  setSessionsByEngine: Dispatch<
    SetStateAction<Record<AgentEngineId, AgentSession[]>>
  >;
}) {
  const {
    activeProfileId,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
    onAuthExpired,
    onTurnDone,
    setSessionsByEngine,
  } = params;

  useLayoutEffect(() => {
    if (!activeProfileId) return;
    let background = "";
    const latest = new Map<string, OmniOrder>();
    // 工作空间内的自动化串行运行。结果按需从历史加载，避免把后台流拼入当前聊天。
    const offAutomation = onAgentEvent<{
      profileId: string;
      turnId?: string;
      status: string;
    }>(AGENT_EVENT_AUTOMATION, (event) => {
      if (event.profileId !== activeProfileId || !event.turnId) return;
      if (event.status === "running") background = event.turnId;
      else if (background === event.turnId) background = "";
    });
    const offDelta = onAgentEvent<AgentTurnDeltaEvent>(
      AGENT_EVENT_TURN_DELTA,
      (ev) => {
        const isBackground = ev.turnId === background;
        if (ev.profileId && ev.profileId !== activeProfileId) return;
        if (isBackground && !ev.progress?.omni) {
          // 只续写用户已打开的执行，后台事件不能抢占前台的输入和运行状态。
          setTurnsBySession((sessions) => {
            const turns = sessions[ev.sessionId];
            if (!turns?.some((item) => item.id === ev.turnId)) return sessions;
            return {
              ...sessions,
              [ev.sessionId]: applyTurnDeltaToTurns(turns, ev),
            };
          });
          return;
        }
        if (ev.progress?.omni) {
          const { seq, streamSeq } = ev.progress.omni;
          if (compareOmniOrder(latest.get(ev.turnId), ev.progress.omni) >= 0)
            return;
          latest.set(ev.turnId, { seq, streamSeq });
          if (ev.status === "running" && !isBackground)
            setRunningTurn(
              (cur) =>
                cur ?? {
                  engine: "omni",
                  turnId: ev.turnId,
                  sessionId: ev.sessionId,
                },
            );
        }
        setTurnsBySession((sessions) => {
          const turns = sessions[ev.sessionId] ?? [];
          const next = applyTurnDeltaToTurns(turns, ev);
          return next === turns
            ? sessions
            : { ...sessions, [ev.sessionId]: next };
        });
        if (ev.status !== "running") {
          onTurnDone?.(ev.turnId, ev.remoteSessionId);
          const engine = ev.engine as AgentEngineId;
          if (ev.remoteSessionId && isLocalCliEngine(engine))
            setSessionsByEngine((prev) => ({
              ...prev,
              [engine]: prev[engine].map((session) =>
                session.id === ev.sessionId
                  ? { ...session, remoteSessionId: ev.remoteSessionId! }
                  : session,
              ),
            }));
          setRunningTurn((cur) => (cur?.turnId === ev.turnId ? null : cur));
          if (
            ev.status === "failed" &&
            ev.errorMessage &&
            /尚未登录|登录态已过期|authentication required|please use \/login/i.test(
              ev.errorMessage,
            )
          ) {
            onAuthExpired?.();
          }
        }
      },
    );
    const offTrace = onAgentEvent<AgentToolTraceEvent>(
      AGENT_EVENT_TOOL_TRACE,
      (ev) => {
        if (ev.turnId && ev.turnId === background) return;
        if (ev.profileId && ev.profileId !== activeProfileId) return;
        const sid = ev.sessionId || runningRef.current?.sessionId;
        if (!sid) return;
        setTurnsBySession((p) => ({
          ...p,
          [sid]: applyToolTraceToTurns(
            p[sid] ?? [],
            ev,
            runningRef.current?.turnId,
          ),
        }));
      },
    );
    return () => {
      offDelta();
      offAutomation();
      offTrace();
    };
  }, [
    onAuthExpired,
    onTurnDone,
    setSessionsByEngine,
    activeProfileId,
    runningRef,
    setRunningTurn,
    setTurnsBySession,
  ]);
}
