import { useEffect, useRef, type Dispatch, type SetStateAction } from "react";
import type {
  AgentSession,
  AgentToolTraceEvent,
  AgentTurn,
  AgentTurnDeltaEvent,
  LocalCliEngineId,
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

export interface RunningTurnRef {
  turnId: string;
  sessionId: string;
  engine: LocalCliEngineId;
}

export const EMPTY_SESSIONS: Record<LocalCliEngineId, AgentSession[]> = {
  codex: [],
  codebuddy: [],
  claude: [],
  agy: [],
};
export const EMPTY_IDS: Record<LocalCliEngineId, string> = {
  codex: "",
  codebuddy: "",
  claude: "",
  agy: "",
};

export function useAgentTurnStreamEvents(params: {
  profileRef: { readonly current: string };
  runningRef: { readonly current: RunningTurnRef | null };
  setTurnsBySession: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>;
  setRunningTurn: Dispatch<SetStateAction<RunningTurnRef | null>>;
  onAuthExpired?: () => void;
  onTurnDone?: (turnId: string, remote?: string) => void;
  setSessionsByEngine: Dispatch<
    SetStateAction<Record<LocalCliEngineId, AgentSession[]>>
  >;
}) {
  const {
    profileRef,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
    onAuthExpired,
    onTurnDone,
    setSessionsByEngine,
  } = params;

  const background = useRef("");
  useEffect(() => {
    // 工作空间内的自动化串行运行。结果按需从历史加载，避免把后台流拼入当前聊天。
    const offAutomation = onAgentEvent<{
      profileId: string;
      turnId?: string;
      status: string;
    }>(AGENT_EVENT_AUTOMATION, (event) => {
      if (event.profileId !== profileRef.current || !event.turnId) return;
      if (event.status === "running") background.current = event.turnId;
      else if (background.current === event.turnId) background.current = "";
    });
    const offDelta = onAgentEvent<AgentTurnDeltaEvent>(
      AGENT_EVENT_TURN_DELTA,
      (ev) => {
        if (ev.turnId && ev.turnId === background.current) return;
        if (ev.profileId && ev.profileId !== profileRef.current) return;
        setTurnsBySession((p) => ({
          ...p,
          [ev.sessionId]: applyTurnDeltaToTurns(p[ev.sessionId] ?? [], ev),
        }));
        if (ev.status !== "running") {
          onTurnDone?.(ev.turnId, ev.remoteSessionId);
          const engine = ev.engine as LocalCliEngineId;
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
        if (ev.turnId && ev.turnId === background.current) return;
        if (ev.profileId && ev.profileId !== profileRef.current) return;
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
    profileRef,
    runningRef,
    setRunningTurn,
    setTurnsBySession,
  ]);
}
