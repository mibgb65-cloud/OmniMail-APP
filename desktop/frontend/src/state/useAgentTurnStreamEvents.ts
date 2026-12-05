import { useEffect, type Dispatch, type SetStateAction } from "react";
import type {
  AgentToolTraceEvent,
  AgentTurn,
  AgentTurnDeltaEvent,
  LocalCliEngineId,
} from "../types/agent";
import {
  AGENT_EVENT_TOOL_TRACE,
  AGENT_EVENT_TURN_DELTA,
  onAgentEvent,
} from "./agentEventDispatch";
import { applyToolTraceToTurns, applyTurnDeltaToTurns } from "./agentTurnMerge";

export interface RunningTurnRef {
  turnId: string;
  sessionId: string;
  engine: LocalCliEngineId;
}

export function useAgentTurnStreamEvents(params: {
  profileRef: { readonly current: string };
  runningRef: { readonly current: RunningTurnRef | null };
  setTurnsBySession: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>;
  setRunningTurn: Dispatch<SetStateAction<RunningTurnRef | null>>;
}) {
  const { profileRef, runningRef, setTurnsBySession, setRunningTurn } = params;

  useEffect(() => {
    const offDelta = onAgentEvent<AgentTurnDeltaEvent>(
      AGENT_EVENT_TURN_DELTA,
      (ev) => {
        if (ev.profileId && ev.profileId !== profileRef.current) return;
        setTurnsBySession((p) => ({
          ...p,
          [ev.sessionId]: applyTurnDeltaToTurns(p[ev.sessionId] ?? [], ev),
        }));
        if (ev.status !== "running") {
          setRunningTurn((cur) => (cur?.turnId === ev.turnId ? null : cur));
        }
      },
    );
    const offTrace = onAgentEvent<AgentToolTraceEvent>(
      AGENT_EVENT_TOOL_TRACE,
      (ev) => {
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
      offTrace();
    };
  }, [profileRef, runningRef, setRunningTurn, setTurnsBySession]);
}
