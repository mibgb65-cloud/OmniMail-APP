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
    async (engine: AgentEngineId) => {
      const patch: Partial<AppSettings> = isLocalCliEngine(engine)
        ? { agentActiveEngine: engine, agentDefaultCliEngine: engine }
        : { agentActiveEngine: engine };
      deps.applySettingsFromBackend(patch);
      try {
        await profileApi.updateAppSettings(patch);
      } catch (err) {
        deps.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      }
    },
    [deps],
  );

  const setDefaultCliEngine = useCallback(
    async (engine: LocalCliEngineId) => {
      const patch: Partial<AppSettings> = isLocalCliEngine(
        deps.settings.agentActiveEngine,
      )
        ? { agentDefaultCliEngine: engine, agentActiveEngine: engine }
        : { agentDefaultCliEngine: engine };
      deps.applySettingsFromBackend(patch);
      try {
        await profileApi.updateAppSettings(patch);
      } catch (err) {
        deps.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      }
    },
    [deps],
  );

  const setCredentialMode = useCallback(
    async (mode: AgentCredentialMode) => {
      deps.applySettingsFromBackend({ agentCredentialMode: mode });
      try {
        await profileApi.updateAppSettings({ agentCredentialMode: mode });
        setEngines(await agentApi.probeEngines());
      } catch (err) {
        deps.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      }
    },
    [deps],
  );

  const pickKnowledgeDir = useCallback(async () => {
    try {
      const next = await agentApi.pickKnowledgeDirectory();
      setKbScan(next);
      deps.applySettingsFromBackend({ agentKnowledgeDir: next.dir });
    } catch (err) {
      deps.pushToast({
        tone: "warning",
        title: parseBackendError(err).message,
      });
    }
  }, [deps]);

  const clearKnowledgeDir = useCallback(async () => {
    try {
      await profileApi.updateAppSettings({ agentKnowledgeDir: "" });
      deps.applySettingsFromBackend({ agentKnowledgeDir: "" });
      setKbScan(emptyKnowledgeScan());
    } catch (err) {
      deps.pushToast({
        tone: "warning",
        title: parseBackendError(err).message,
      });
    }
  }, [deps]);

  const startLogin = useCallback(
    async (engine: LocalCliEngineId) => {
      setLoginState({ profileId: deps.activeProfileId, engine });
      try {
        await agentApi.startEngineLogin(engine);
        setEngines(await agentApi.probeEngines());
      } catch (err) {
        deps.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      } finally {
        setLoginState(null);
      }
    },
    [deps],
  );

  const setEngineModel = useCallback(
    async (engine: LocalCliEngineId, model: string) => {
      const cleaned = model.trim();
      const patch: Partial<AppSettings> =
        engine === "codex"
          ? { agentCodexModel: cleaned }
          : engine === "codebuddy"
            ? { agentCodebuddyModel: cleaned }
            : engine === "claude"
              ? { agentClaudeModel: cleaned }
              : { agentAgyModel: cleaned };
      deps.applySettingsFromBackend(patch);
      try {
        await profileApi.updateAppSettings(patch);
      } catch (err) {
        deps.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      }
    },
    [deps],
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
    setEngineModel,
    pickKnowledgeDir,
    clearKnowledgeDir,
    startLogin,
  };
}
