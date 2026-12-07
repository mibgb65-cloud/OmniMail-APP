import { useCallback, useEffect, useRef, useState } from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
import type { AgentTurn, AgentWorkspaceSnapshot } from "../types/agent";
import {
  getSelectedEngineModel,
  isLocalCliEngine,
  mergeSubmittedTurnPair,
} from "./agentTurnMerge";
import {
  useAgentConfigActions,
  type AgentConfigDeps,
} from "./useAgentConfigActions";
import { useAgentPermissionPrompts } from "./useAgentPermissionPrompts";
import {
  EMPTY_IDS,
  EMPTY_SESSIONS,
  useAgentSessionBootstrap,
  useAgentTurnStreamEvents,
  type RunningTurnRef,
} from "./useAgentTurnStreamEvents";

interface AgentStoreDeps extends AgentConfigDeps {
  aiOpen: boolean;
  getWorkspaceSnapshot?: () => AgentWorkspaceSnapshot;
}

export function useAgentStore(deps: AgentStoreDeps) {
  const config = useAgentConfigActions(deps);
  const { pendingPermissions, resolvePermission, clearTurnPermissions } =
    useAgentPermissionPrompts(deps.activeProfileId);
  const [prevProfileId, setPrevProfileId] = useState(deps.activeProfileId);
  const [sessionsByEngine, setSessionsByEngine] = useState(EMPTY_SESSIONS);
  const [activeSessionByEngine, setActiveSessionByEngine] = useState(EMPTY_IDS);
  const [turnsBySession, setTurnsBySession] = useState<
    Record<string, AgentTurn[]>
  >({});
  const [runningTurn, setRunningTurn] = useState<RunningTurnRef | null>(null);

  const resetSessions = useCallback(() => {
    setSessionsByEngine(EMPTY_SESSIONS);
    setActiveSessionByEngine(EMPTY_IDS);
    setTurnsBySession({});
    setRunningTurn(null);
  }, []);

  if (prevProfileId !== deps.activeProfileId) {
    setPrevProfileId(deps.activeProfileId);
    resetSessions();
  }
  const profileRef = useRef(deps.activeProfileId);
  const runningRef = useRef(runningTurn);
  const depsRef = useRef(deps);
  const inFlightRef = useRef(false);
  const turnsRef = useRef(turnsBySession);
  useEffect(() => {
    profileRef.current = deps.activeProfileId;
    runningRef.current = runningTurn;
    depsRef.current = deps;
    turnsRef.current = turnsBySession;
  }, [deps, runningTurn, turnsBySession]);

  const activeEngine = deps.settings.agentActiveEngine || "omni";
  useAgentSessionBootstrap({
    activeEngine,
    activeProfileId: deps.activeProfileId,
    setSessionsByEngine,
    setActiveSessionByEngine,
    setTurnsBySession,
  });
  useAgentTurnStreamEvents({
    profileRef,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
    onAuthExpired: config.refreshProbe,
    onTurnDone: clearTurnPermissions,
  });
  const startNewSession = useCallback(async () => {
    if (!isLocalCliEngine(activeEngine)) return;
    const created = await agentApi.createSession(activeEngine);
    setSessionsByEngine((p) => ({
      ...p,
      [activeEngine]: [created, ...p[activeEngine]],
    }));
    setActiveSessionByEngine((p) => ({ ...p, [activeEngine]: created.id }));
    setTurnsBySession((p) => ({ ...p, [created.id]: [] }));
  }, [activeEngine]);
  const selectSession = useCallback(
    async (sessionId: string) => {
      if (!isLocalCliEngine(activeEngine) || !sessionId) return;
      setActiveSessionByEngine((p) => ({ ...p, [activeEngine]: sessionId }));
      if (turnsBySession[sessionId]) return;
      const turns = await agentApi.getSessionTurns(sessionId).catch(() => null);
      if (turns) setTurnsBySession((p) => ({ ...p, [sessionId]: turns }));
    },
    [activeEngine, turnsBySession],
  );

  const sendTurn = useCallback(
    async (prompt: string, skillId?: string) => {
      const text = prompt.trim();
      if (
        !isLocalCliEngine(activeEngine) ||
        !text ||
        runningRef.current ||
        inFlightRef.current
      )
        return;
      inFlightRef.current = true;
      try {
        const res = await agentApi.sendTurn({
          sessionId: activeSessionByEngine[activeEngine] || "",
          engine: activeEngine,
          model: getSelectedEngineModel(depsRef.current.settings, activeEngine),
          prompt: text,
          skillId,
          workspaceContext: depsRef.current.getWorkspaceSnapshot?.(),
        });
        setSessionsByEngine((p) => ({
          ...p,
          [activeEngine]: [
            res.session,
            ...p[activeEngine].filter((s) => s.id !== res.session.id),
          ],
        }));
        setActiveSessionByEngine((p) => ({
          ...p,
          [activeEngine]: res.session.id,
        }));
        const { effectiveAssistant } = mergeSubmittedTurnPair(
          turnsRef.current[res.session.id] ?? [],
          res.userTurn,
          res.assistantTurn,
        );
        setTurnsBySession((p) => ({
          ...p,
          [res.session.id]: mergeSubmittedTurnPair(
            p[res.session.id] ?? [],
            res.userTurn,
            res.assistantTurn,
          ).nextTurns,
        }));
        const runRef =
          effectiveAssistant.status === "running"
            ? {
                turnId: effectiveAssistant.id,
                sessionId: res.session.id,
                engine: activeEngine,
              }
            : null;
        setRunningTurn(runRef);
      } catch (err) {
        depsRef.current.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      } finally {
        inFlightRef.current = false;
      }
    },
    [activeEngine, activeSessionByEngine],
  );

  const cancelActiveTurn = useCallback(async () => {
    if (!runningTurn) return;
    clearTurnPermissions(runningTurn.turnId);
    await agentApi.cancelTurn(runningTurn.turnId);
    setTurnsBySession((p) => ({
      ...p,
      [runningTurn.sessionId]: (p[runningTurn.sessionId] ?? []).map((t) =>
        t.id === runningTurn.turnId ? { ...t, status: "interrupted" } : t,
      ),
    }));
    setRunningTurn(null);
  }, [clearTurnPermissions, runningTurn]);

  const activeSessionId = isLocalCliEngine(activeEngine)
    ? activeSessionByEngine[activeEngine]
    : "";
  const activeEngineStatus = isLocalCliEngine(activeEngine)
    ? config.engines.find((item) => item.id === activeEngine)
    : undefined;
  const mcpSessionLive = Boolean(
    runningTurn ||
    (deps.aiOpen &&
      activeEngineStatus?.installed &&
      activeEngineStatus?.authenticated),
  );

  return {
    ...config,
    activeEngine,
    activeEngineStatus,
    sessionsByEngine,
    activeSessionId,
    activeTurns: activeSessionId ? (turnsBySession[activeSessionId] ?? []) : [],
    runningTurn,
    pendingPermissions,
    resolvePermission,
    mcpSessionLive,
    resetSessions,
    startNewSession,
    selectSession,
    sendTurn,
    cancelActiveTurn,
  };
}
