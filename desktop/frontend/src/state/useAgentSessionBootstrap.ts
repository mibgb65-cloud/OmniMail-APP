import { useEffect, useState, type Dispatch, type SetStateAction } from "react";
import { agentApi } from "../services/backendClient";
import type { AgentSession, AgentTurn, LocalCliEngineId } from "../types/agent";

export function useAgentSessionBootstrap(params: {
  activeEngine: LocalCliEngineId;
  enabled: boolean;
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
    enabled,
    activeProfileId,
    setSessionsByEngine,
    setActiveSessionByEngine,
    setTurnsBySession,
  } = params;

  const [attempt, setAttempt] = useState(0);
  const key = JSON.stringify([activeProfileId, activeEngine, attempt]);
  const [loaded, setLoaded] = useState<{ key: string; failed: boolean }>();

  if (loaded && (!enabled || loaded.key !== key)) setLoaded(undefined);

  useEffect(() => {
    if (!enabled) return;
    let cancelled = false;
    void agentApi
      .listSessions(activeEngine)
      .then(async (list) => {
        if (cancelled) return;
        const firstId = list.find((item) => !item.archived)?.id ?? "";
        const turns = firstId ? await agentApi.getSessionTurns(firstId) : [];
        if (cancelled) return;
        // 会话和消息一起就绪后再切入，避免在还原空档里误建新对话。
        setSessionsByEngine((prev) => ({ ...prev, [activeEngine]: list }));
        if (firstId) {
          setActiveSessionByEngine((prev) =>
            prev[activeEngine] ? prev : { ...prev, [activeEngine]: firstId },
          );
          setTurnsBySession((prev) =>
            prev[firstId] ? prev : { ...prev, [firstId]: turns },
          );
        }
        setLoaded({ key, failed: false });
      })
      .catch(() => {
        if (!cancelled) setLoaded({ key, failed: true });
      });
    return () => {
      cancelled = true;
    };
  }, [
    activeEngine,
    enabled,
    key,
    setActiveSessionByEngine,
    setSessionsByEngine,
    setTurnsBySession,
  ]);
  return {
    loading: enabled && key !== loaded?.key,
    failed: key === loaded?.key && loaded.failed,
    retry: () => setAttempt((n) => n + 1),
  };
}
