import { useEffect, type Dispatch, type SetStateAction } from "react";
import { agentApi } from "../services/backendClient";
import type {
  AgentSession,
  AgentToolTraceEvent,
  AgentTurn,
  AgentTurnDeltaEvent,
  LocalCliEngineId,
} from "../types/agent";
import type { AgentEngineId } from "../types/settings";
import {
  AGENT_EVENT_TOOL_TRACE,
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

export function useAgentSessionBootstrap(params: {
  activeEngine: AgentEngineId;
  activeProfileId: string;
  setSessionsByEngine: Dispatch<
    SetStateAction<Record<LocalCliEngineId, AgentSession[]>>
  >;
  setActiveSessionByEngine: Dispatch<
    SetStateAction<Record<LocalCliEngineId, string>>
  >;
  setTurnsBySession: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>;
}) {
  const {
    activeEngine,
    activeProfileId,
    setSessionsByEngine,
    setActiveSessionByEngine,
    setTurnsBySession,
  } = params;

  useEffect(() => {
    if (!isLocalCliEngine(activeEngine)) return;
    let cancelled = false;
    void agentApi
      .listSessions(activeEngine)
      .then(async (list) => {
        if (cancelled) return;
        setSessionsByEngine((prev) => ({ ...prev, [activeEngine]: list }));
        const firstId = list[0]?.id ?? "";
        if (!firstId) return;
        setActiveSessionByEngine((prev) =>
          prev[activeEngine] ? prev : { ...prev, [activeEngine]: firstId },
        );
        const turns = await agentApi.getSessionTurns(firstId);
        if (!cancelled)
          setTurnsBySession((prev) => ({ ...prev, [firstId]: turns }));
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [
    activeEngine,
    activeProfileId,
    setActiveSessionByEngine,
    setSessionsByEngine,
    setTurnsBySession,
  ]);
}

export function useAgentTurnStreamEvents(params: {
  profileRef: { readonly current: string };
  runningRef: { readonly current: RunningTurnRef | null };
  setTurnsBySession: Dispatch<SetStateAction<Record<string, AgentTurn[]>>>;
  setRunningTurn: Dispatch<SetStateAction<RunningTurnRef | null>>;
  onAuthExpired?: () => void;
  onTurnDone?: (turnId: string) => void;
}) {
  const {
    profileRef,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
    onAuthExpired,
    onTurnDone,
  } = params;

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
          onTurnDone?.(ev.turnId);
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
  }, [
    onAuthExpired,
    onTurnDone,
    profileRef,
    runningRef,
    setRunningTurn,
    setTurnsBySession,
  ]);
}
