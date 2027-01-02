import { useCallback } from "react";
import {
  agentApi,
  parseBackendError,
  profileApi,
} from "../services/backendClient";
import { emptyKnowledgeScan } from "../services/agentMockData";
import { useAgentProbe } from "./useAgentProbe";
import { useAgentLoginState } from "./useAgentLoginState";
import type { AgentWorkspaceSnapshot, AgentEngineId } from "../types/agent";
import type {
  AgentCredentialMode,
  AppSettings,
  CodebuddyAuthMode,
} from "../types/settings";

export interface AgentConfigDeps {
  activeProfileId: string;
  settings: AppSettings;
  applySettingsFromBackend: (
    patch: Partial<AppSettings>,
    profileId?: string,
  ) => void;
  pushToast: (n: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}

export interface AgentStoreDeps extends AgentConfigDeps {
  aiOpen?: boolean;
  getWorkspaceSnapshot?: () => AgentWorkspaceSnapshot;
}

export function useAgentConfigActions(deps: AgentStoreDeps) {
  const { setKbScan, ...probe } = useAgentProbe(
    deps.activeProfileId,
    deps.aiOpen,
    JSON.stringify([
      deps.settings.aiEnabled,
      deps.settings.aiProvider,
      deps.settings.aiModel,
      deps.settings.aiBaseUrl,
      deps.settings.aiApiKeyMasked,
    ]),
  );
  const { refreshProbe } = probe;
  const warnErr = useCallback(
    (err: unknown) =>
      deps.pushToast({
        tone: "warning",
        title: parseBackendError(err).message,
      }),
    [deps],
  );

  const login = useAgentLoginState({
    activeProfileId: deps.activeProfileId,
    onAuthenticated: refreshProbe,
    onError: warnErr,
  });

  const persistPatch = useCallback(
    async (patch: Partial<AppSettings>, reprobe = false) => {
      try {
        await profileApi.updateAppSettings(deps.activeProfileId, patch);
        deps.applySettingsFromBackend(
          patch.agentActiveEngine
            ? { ...patch, agentEngineChosen: true }
            : patch,
          deps.activeProfileId,
        );
        if (reprobe) await refreshProbe();
        return true;
      } catch (err) {
        warnErr(err);
        return false;
      }
    },
    [deps, warnErr, refreshProbe],
  );

  const setDefaultCliEngine = useCallback(
    (engine: AgentEngineId) =>
      persistPatch({
        ...(engine === "omni" ? {} : { agentDefaultCliEngine: engine }),
        agentActiveEngine: engine,
      }),
    [persistPatch],
  );

  const setCredentialMode = useCallback(
    (mode: AgentCredentialMode) =>
      persistPatch({ agentCredentialMode: mode }, true),
    [persistPatch],
  );

  const setOmniAdvancedPermissions = useCallback(
    (omniAdvancedPermissions: boolean) =>
      persistPatch({ omniAdvancedPermissions }),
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
    const profileId = deps.activeProfileId;
    try {
      const next = await agentApi.pickKnowledgeDirectory();
      setKbScan(next);
      deps.applySettingsFromBackend({ agentKnowledgeDir: next.dir }, profileId);
    } catch (err) {
      warnErr(err);
    }
  }, [deps, warnErr, setKbScan]);

  const clearKnowledgeDir = useCallback(async () => {
    if (await persistPatch({ agentKnowledgeDir: "" })) {
      setKbScan(emptyKnowledgeScan());
    }
  }, [persistPatch, setKbScan]);

  const setEngineModel = useCallback(
    (engine: AgentEngineId, model: string) => {
      const cleaned = model.trim();
      if (engine === "omni") return persistPatch({ agentOmniModel: cleaned });
      const key =
        engine === "codex"
          ? "agentCodexModel"
          : engine === "codebuddy"
            ? "agentCodebuddyModel"
            : engine === "claude"
              ? "agentClaudeModel"
              : "agentAgyModel";
      return persistPatch({ [key]: cleaned });
    },
    [persistPatch],
  );

  return {
    ...probe,
    loggingInEngine: login.loggingInEngine,
    loginAuthUrl: login.loginAuthUrl,
    setDefaultCliEngine,
    activateSessionEngine: (agentActiveEngine: AgentEngineId) =>
      persistPatch({ agentActiveEngine }),
    setCredentialMode,
    setOmniAdvancedPermissions,
    saveAutoApprove: (omniAutoApprove: boolean) =>
      persistPatch({ omniAutoApprove }),
    setCodebuddyAuthConfig,
    setEngineModel,
    pickKnowledgeDir,
    clearKnowledgeDir,
    startLogin: login.startLogin,
    cancelLogin: login.cancelLogin,
  };
}
