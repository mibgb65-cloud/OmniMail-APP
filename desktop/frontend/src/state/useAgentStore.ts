import { useCallback, useLayoutEffect, useRef, useState } from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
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
  type Turns,
  useAgentSubmission,
  useRunningTurn,
  runningRefFor,
  submissionOptions,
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
} from "./useAgentTurnStreamEvents";

export function useAgentStore(deps: AgentStoreDeps) {
  const config = useAgentConfigActions(deps);
  const { pendingPermissions, resolvePermission, clearTurnPermissions } =
    useAgentPermissionPrompts(deps.activeProfileId);
  const [owner, setOwner] = useState({ profile: deps.activeProfileId });
  const [sessionsByEngine, setSessionsByEngine] = useState(EMPTY_SESSIONS);
  const [activeSessionByEngine, setActiveSessionByEngine] = useState(EMPTY_IDS);
  const [turnsBySession, setTurnsBySession] = useState<Turns>({});
  const omniId = activeSessionByEngine.omni;
  const [runningTurn, setRunningTurn] = useRunningTurn(turnsBySession, omniId);
  if (owner.profile !== deps.activeProfileId) {
    setOwner({ profile: deps.activeProfileId });
    setSessionsByEngine(EMPTY_SESSIONS);
    setActiveSessionByEngine(EMPTY_IDS);
    setTurnsBySession({});
    setRunningTurn(null);
  }
  const runningRef = useRef(runningTurn);
  const depsRef = useRef(deps);
  const { submissionRef, active, handleDone, approval, bind } =
    useAgentSubmission(owner, omniId, clearTurnPermissions, {
      auto: deps.settings.omniAutoApprove,
      save: config.saveAutoApprove,
    });
  useLayoutEffect(() => {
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
    activeProfileId: deps.activeProfileId,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
    onAuthExpired: config.refreshProbe,
    onTurnDone: handleDone,
    setSessionsByEngine,
  });
  const actions = useSessionActions({
    engine: activeEngine,
    active,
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
      if (!active() || !text || runningRef.current || submissionRef.current)
        return false;
      const earlyDone = new Map<string, string>();
      submissionRef.current = earlyDone;
      try {
        const res = await agentApi.sendTurn({
          sessionId: activeSessionByEngine[activeEngine] || "",
          engine: activeEngine,
          model:
            queued?.model ??
            getSelectedEngineModel(depsRef.current.settings, activeEngine),
          prompt: text,
          ...submissionOptions(activeEngine, queued),
          ...(effort ? { effort } : {}),
          skillId,
          workspaceContext:
            queued?.workspace ?? depsRef.current.getWorkspaceSnapshot?.(),
          ...(queued ? { pinWorkspace: true } : {}),
        });
        if (!active()) return false;
        if (activeEngine === "omni" && !activeSessionByEngine.omni)
          bind(res.session.id, queued?.approvalMode);
        const early = earlyDone.get(res.assistantTurn.id);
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
          early === undefined
            ? runningRefFor(res.session.id, res.assistantTurn, activeEngine)
            : null;
        runningRef.current = runRef;
        setRunningTurn(runRef);
        return true;
      } catch (err) {
        if (!active()) return false;
        depsRef.current.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
        return false;
      } finally {
        if (submissionRef.current === earlyDone) submissionRef.current = null;
      }
    },
    [
      bind,
      activeEngine,
      activeSessionByEngine,
      active,
      submissionRef,
      setRunningTurn,
    ],
  );
  const cancelActiveTurn = useCancelTurn(
    active,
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
    approval,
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
    ...actions,
    sendTurn,
    cancelActiveTurn,
  };
}
