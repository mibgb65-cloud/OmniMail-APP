import { useCallback, useEffect, useRef, useState } from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
import type { AgentTurn } from "../types/agent";
import {
  getSelectedEngineModel,
  resolvePreferredCliEngine,
  mergeSubmittedTurnPair,
} from "./agentTurnMerge";
import {
  useAgentConfigActions,
  type AgentStoreDeps,
} from "./useAgentConfigActions";
import { useAgentQueue, type QueuedContext } from "./useAgentQueue";
import {
  useAgentSubmission,
  hasLiveMcp,
  useCancelTurn,
} from "./useAgentSubmission";
import { useAgentSessionBootstrap } from "./useAgentSessionBootstrap";
import { useSessionActions } from "./useSessionActions";
import { useAgentPermissionPrompts } from "./useAgentPermissionPrompts";
import {
  EMPTY_IDS,
  EMPTY_SESSIONS,
  useAgentTurnStreamEvents,
  type RunningTurnRef,
} from "./useAgentTurnStreamEvents";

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
  const { inFlightRef, earlyDone, handleDone } =
    useAgentSubmission(clearTurnPermissions);
  useEffect(() => {
    profileRef.current = deps.activeProfileId;
    runningRef.current = runningTurn;
    depsRef.current = deps;
  }, [deps, runningTurn]);

  const activeEngine = resolvePreferredCliEngine(deps.settings, config.engines);
  const sessionLoad = useAgentSessionBootstrap({
    enabled: config.started,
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
    onTurnDone: handleDone,
    setSessionsByEngine,
  });
  const actions = useSessionActions({
    engine: activeEngine,
    profileRef,
    deps,
    setSessions: setSessionsByEngine,
    setActive: setActiveSessionByEngine,
    setTurns: setTurnsBySession,
  });
  const sendTurn = useCallback(
    async (
      prompt: string,
      skillId?: string,
      effort?: string,
      queued?: QueuedContext,
    ) => {
      const text = prompt.trim();
      if (!text || runningRef.current || inFlightRef.current) return false;
      const profile = profileRef.current;
      inFlightRef.current = true;
      try {
        const res = await agentApi.sendTurn({
          sessionId: activeSessionByEngine[activeEngine] || "",
          engine: activeEngine,
          model:
            queued?.model ??
            getSelectedEngineModel(depsRef.current.settings, activeEngine),
          prompt: text,
          ...(effort ? { effort } : {}),
          skillId,
          workspaceContext:
            queued?.workspace ?? depsRef.current.getWorkspaceSnapshot?.(),
          ...(queued ? { pinWorkspace: true } : {}),
        });
        if (profileRef.current !== profile) return false;
        const early = earlyDone.current.get(res.assistantTurn.id);
        setSessionsByEngine((p) => ({
          ...p,
          [activeEngine]: [
            early ? { ...res.session, remoteSessionId: early } : res.session,
            ...p[activeEngine].filter((s) => s.id !== res.session.id),
          ],
        }));
        setActiveSessionByEngine((p) => ({
          ...p,
          [activeEngine]: res.session.id,
        }));
        setTurnsBySession((p) => ({
          ...p,
          [res.session.id]: mergeSubmittedTurnPair(
            p[res.session.id] ?? [],
            res.userTurn,
            res.assistantTurn,
          ).nextTurns,
        }));
        const runRef =
          early === undefined && res.assistantTurn.status === "running"
            ? {
                turnId: res.assistantTurn.id,
                sessionId: res.session.id,
                engine: activeEngine,
              }
            : null;
        runningRef.current = runRef;
        setRunningTurn(runRef);
        return true;
      } catch (err) {
        depsRef.current.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
        return false;
      } finally {
        earlyDone.current.clear();
        inFlightRef.current = false;
      }
    },
    [activeEngine, activeSessionByEngine, earlyDone, inFlightRef],
  );

  const cancelActiveTurn = useCancelTurn(
    runningTurn,
    setRunningTurn,
    setTurnsBySession,
    clearTurnPermissions,
    deps.pushToast,
  );

  const activeSessionId = activeSessionByEngine[activeEngine];
  const activeTurns = turnsBySession[activeSessionId] ?? [];
  const items = useAgentQueue({
    profile: deps.activeProfileId,
    session: activeSessionId,
    running: runningTurn,
    maintaining: actions.maintaining,
    last: activeTurns.at(-1),
    snapshot: deps.getWorkspaceSnapshot,
    send: sendTurn,
  });
  return {
    ...config,
    sessionLoad,
    activeEngine,
    activeEngineStatus: config.engines.find((item) => item.id === activeEngine),
    sessionsByEngine,
    activeSessionId,
    activeTurns,
    items,
    runningTurn,
    pendingPermissions,
    resolvePermission,
    mcpSessionLive: hasLiveMcp(runningTurn, turnsBySession),
    resetSessions,
    ...actions,
    sendTurn,
    cancelActiveTurn,
  };
}
