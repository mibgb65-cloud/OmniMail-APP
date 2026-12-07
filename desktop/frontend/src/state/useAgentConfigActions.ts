import { useCallback, useEffect, useState } from "react";
import {
  agentApi,
  parseBackendError,
  profileApi,
} from "../services/backendClient";
import { emptyKnowledgeScan } from "../services/agentMockData";
import { isLocalCliEngine } from "./agentTurnMerge";
import type {
  AgentEngineStatus,
  AgentKnowledgeScan,
  LocalCliEngineId,
} from "../types/agent";
import type {
  AgentCredentialMode,
  AgentEngineId,
  AppSettings,
  CodebuddyAuthMode,
} from "../types/settings";

export interface AgentConfigDeps {
  activeProfileId: string;
  settings: AppSettings;
  applySettingsFromBackend: (patch: Partial<AppSettings>) => void;
  pushToast: (n: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}

export function useAgentConfigActions(deps: AgentConfigDeps) {
  const [engines, setEngines] = useState<AgentEngineStatus[]>([]);
  const [probing, setProbing] = useState(false);
  const [loginState, setLoginState] = useState<{
    profileId: string;
    engine: LocalCliEngineId;
  } | null>(null);
  const [kbScan, setKbScan] = useState<AgentKnowledgeScan>(emptyKnowledgeScan);
  const loggingInEngine =
    loginState?.profileId === deps.activeProfileId ? loginState.engine : null;

  const warnErr = useCallback(
    (err: unknown) =>
      deps.pushToast({
        tone: "warning",
        title: parseBackendError(err).message,
      }),
    [deps],
  );

  const persistPatch = useCallback(
    async (patch: Partial<AppSettings>, reprobe = false) => {
      deps.applySettingsFromBackend(patch);
      try {
        await profileApi.updateAppSettings(patch);
        if (reprobe) setEngines(await agentApi.probeEngines());
        return true;
      } catch (err) {
        warnErr(err);
        return false;
      }
    },
    [deps, warnErr],
  );

  const refreshProbe = useCallback(async () => {
    setProbing(true);
    try {
      const [probed, kb] = await Promise.all([
        agentApi.probeEngines(),
        agentApi.inspectKnowledgeDirectory(),
      ]);
      setEngines(probed);
      setKbScan(kb);
    } catch {
      // PIN 未解锁或初始化阶段保持安全默认态
    } finally {
      setProbing(false);
    }
  }, []);

  useEffect(() => {
    void Promise.resolve().then(() => refreshProbe());
  }, [deps.activeProfileId, refreshProbe]);

  const setActiveEngine = useCallback(
    (engine: AgentEngineId) =>
      persistPatch(
        isLocalCliEngine(engine)
          ? { agentActiveEngine: engine, agentDefaultCliEngine: engine }
          : { agentActiveEngine: engine },
      ),
    [persistPatch],
  );

  const setDefaultCliEngine = useCallback(
    (engine: LocalCliEngineId) =>
      persistPatch(
        isLocalCliEngine(deps.settings.agentActiveEngine)
          ? { agentDefaultCliEngine: engine, agentActiveEngine: engine }
          : { agentDefaultCliEngine: engine },
      ),
    [deps.settings.agentActiveEngine, persistPatch],
  );

  const setCredentialMode = useCallback(
    (mode: AgentCredentialMode) =>
      persistPatch({ agentCredentialMode: mode }, true),
    [persistPatch],
  );

  const setCodebuddyAuthConfig = useCallback(
    (mode: CodebuddyAuthMode, endpoint?: string) => {
      const patch: Partial<AppSettings> = { agentCodebuddyAuthMode: mode };
      if (endpoint !== undefined)
        patch.agentCodebuddyEndpoint = endpoint.trim();
      return persistPatch(patch, true);
    },
    [persistPatch],
  );

  const pickKnowledgeDir = useCallback(async () => {
    try {
      const next = await agentApi.pickKnowledgeDirectory();
      setKbScan(next);
      deps.applySettingsFromBackend({ agentKnowledgeDir: next.dir });
    } catch (err) {
      warnErr(err);
    }
  }, [deps, warnErr]);

  const clearKnowledgeDir = useCallback(async () => {
    if (await persistPatch({ agentKnowledgeDir: "" })) {
      setKbScan(emptyKnowledgeScan());
    }
  }, [persistPatch]);

  const startLogin = useCallback(
    async (engine: LocalCliEngineId) => {
      setLoginState({ profileId: deps.activeProfileId, engine });
      try {
        await agentApi.startEngineLogin(engine);
        setEngines(await agentApi.probeEngines());
      } catch (err) {
        warnErr(err);
      } finally {
        setLoginState(null);
      }
    },
    [deps.activeProfileId, warnErr],
  );

  const setEngineModel = useCallback(
    (engine: LocalCliEngineId, model: string) => {
      const cleaned = model.trim();
      return persistPatch(
        engine === "codex"
          ? { agentCodexModel: cleaned }
          : engine === "codebuddy"
            ? { agentCodebuddyModel: cleaned }
            : engine === "claude"
              ? { agentClaudeModel: cleaned }
              : { agentAgyModel: cleaned },
      );
    },
    [persistPatch],
  );

  return {
    engines,
    probing,
    loggingInEngine,
    kbScan,
    refreshProbe,
    setActiveEngine,
    setDefaultCliEngine,
    setCredentialMode,
    setCodebuddyAuthConfig,
    setEngineModel,
    pickKnowledgeDir,
    clearKnowledgeDir,
    startLogin,
  };
}
