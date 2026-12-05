import { useCallback, useEffect, useRef, useState } from "react";
import { agentApi, parseBackendError } from "../services/backendClient";
import type { AgentSession, AgentTurn, LocalCliEngineId } from "../types/agent";
import type { AppSettings } from "../types/settings";
import { isLocalCliEngine } from "./agentTurnMerge";
import { useAgentConfigActions } from "./useAgentConfigActions";
import {
  useAgentTurnStreamEvents,
  type RunningTurnRef,
} from "./useAgentTurnStreamEvents";

interface AgentStoreDeps {
  activeProfileId: string;
  settings: AppSettings;
  aiOpen: boolean;
  applySettingsFromBackend: (patch: Partial<AppSettings>) => void;
  pushToast: (n: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}

export function useAgentStore(deps: AgentStoreDeps) {
  const config = useAgentConfigActions(deps);
  const [prevProfileId, setPrevProfileId] = useState(deps.activeProfileId);
  const [sessionsByEngine, setSessionsByEngine] = useState<
    Record<LocalCliEngineId, AgentSession[]>
  >({ codex: [], claude: [], agy: [] });
  const [activeSessionByEngine, setActiveSessionByEngine] = useState<
    Record<LocalCliEngineId, string>
  >({ codex: "", claude: "", agy: "" });
  const [turnsBySession, setTurnsBySession] = useState<
    Record<string, AgentTurn[]>
  >({});
  const [runningTurn, setRunningTurn] = useState<RunningTurnRef | null>(null);
  if (prevProfileId !== deps.activeProfileId) {
    setPrevProfileId(deps.activeProfileId);
    setSessionsByEngine({ codex: [], claude: [], agy: [] });
    setActiveSessionByEngine({ codex: "", claude: "", agy: "" });
    setTurnsBySession({});
    setRunningTurn(null);
  }
  const profileRef = useRef(deps.activeProfileId);
  const runningRef = useRef(runningTurn);
  useEffect(() => {
    profileRef.current = deps.activeProfileId;
    runningRef.current = runningTurn;
  }, [deps.activeProfileId, runningTurn]);

  const resetSessions = useCallback(() => {
    setSessionsByEngine({ codex: [], claude: [], agy: [] });
    setActiveSessionByEngine({ codex: "", claude: "", agy: "" });
    setTurnsBySession({});
    setRunningTurn(null);
  }, []);

  const activeEngine = deps.settings.agentActiveEngine || "omni";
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
  }, [activeEngine, deps.activeProfileId]);

  useAgentTurnStreamEvents({
    profileRef,
    runningRef,
    setTurnsBySession,
    setRunningTurn,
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

  const sendTurn = useCallback(
    async (prompt: string, skillId?: string) => {
      if (!isLocalCliEngine(activeEngine) || !prompt.trim()) return;
      try {
        const res = await agentApi.sendTurn({
          sessionId: activeSessionByEngine[activeEngine] || "",
          engine: activeEngine,
          prompt: prompt.trim(),
          skillId,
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
        setTurnsBySession((p) => ({
          ...p,
          [res.session.id]: [
            ...(p[res.session.id] ?? []),
            res.userTurn,
            res.assistantTurn,
          ],
        }));
        if (res.assistantTurn.status === "running")
          setRunningTurn({
            turnId: res.assistantTurn.id,
            sessionId: res.session.id,
            engine: activeEngine,
          });
      } catch (err) {
        deps.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      }
    },
    [activeEngine, activeSessionByEngine, deps],
  );

  const cancelActiveTurn = useCallback(async () => {
    if (!runningTurn) return;
    await agentApi.cancelTurn(runningTurn.turnId);
    setTurnsBySession((p) => ({
      ...p,
      [runningTurn.sessionId]: (p[runningTurn.sessionId] ?? []).map((t) =>
        t.id === runningTurn.turnId ? { ...t, status: "interrupted" } : t,
      ),
    }));
    setRunningTurn(null);
  }, [runningTurn]);

  const activeSessionId = isLocalCliEngine(activeEngine)
    ? activeSessionByEngine[activeEngine]
    : "";
  const activeEngineStatus = isLocalCliEngine(activeEngine)
    ? config.engines.find((item) => item.id === activeEngine)
    : undefined;
  const mcpSessionLive = Boolean(
    runningTurn ||
    (deps.aiOpen &&
      isLocalCliEngine(activeEngine) &&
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
    mcpSessionLive,
    resetSessions,
    startNewSession,
    sendTurn,
    cancelActiveTurn,
  };
}
