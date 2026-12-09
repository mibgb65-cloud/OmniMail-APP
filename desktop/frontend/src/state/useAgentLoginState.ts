import { useCallback, useEffect, useRef, useState } from "react";
import { agentApi } from "../services/backendClient";
import {
  AGENT_EVENT_LOGIN_URL,
  onAgentEvent,
  type AgentLoginUrlEvent,
} from "./agentEventDispatch";
import type { AgentEngineStatus, LocalCliEngineId } from "../types/agent";

export function useAgentLoginState({
  activeProfileId,
  onEnginesUpdated,
  onError,
}: {
  activeProfileId: string;
  onEnginesUpdated: (engines: AgentEngineStatus[]) => void;
  onError: (err: unknown) => void;
}) {
  const loginSeqRef = useRef(0);
  const [loginState, setLoginState] = useState<{
    seq: number;
    profileId: string;
    engine: LocalCliEngineId;
    authUrl?: string;
  } | null>(null);

  const activeLogin =
    loginState?.profileId === activeProfileId ? loginState : null;

  useEffect(
    () =>
      onAgentEvent<AgentLoginUrlEvent>(AGENT_EVENT_LOGIN_URL, (ev) => {
        if (!ev?.authUrl) return;
        setLoginState((prev) =>
          prev && prev.profileId === ev.profileId && prev.engine === ev.engine
            ? { ...prev, authUrl: ev.authUrl }
            : prev,
        );
      }),
    [],
  );

  const startLogin = useCallback(
    async (engine: LocalCliEngineId) => {
      const seq = ++loginSeqRef.current;
      setLoginState({ seq, profileId: activeProfileId, engine });
      try {
        await agentApi.startEngineLogin(engine);
        onEnginesUpdated(await agentApi.probeEngines());
      } catch (err) {
        if (loginSeqRef.current === seq) onError(err);
      } finally {
        setLoginState((prev) => (prev?.seq === seq ? null : prev));
      }
    },
    [activeProfileId, onEnginesUpdated, onError],
  );

  const cancelLogin = useCallback(async (engine: LocalCliEngineId) => {
    loginSeqRef.current += 1;
    setLoginState(null);
    await agentApi.cancelEngineLogin(engine).catch(() => undefined);
  }, []);

  return {
    loggingInEngine: activeLogin?.engine ?? null,
    loginAuthUrl: activeLogin?.authUrl ?? "",
    startLogin,
    cancelLogin,
  };
}
