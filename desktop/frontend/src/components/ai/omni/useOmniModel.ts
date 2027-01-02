import { useEffect, useState } from "react";
import { AutomationModels } from "../../../../bindings/omnimail/services/agentservice";
import { useApp } from "../../../state/AppContext";
import {
  AGENT_EVENT_MODELS_UPDATED,
  onAgentEvent,
} from "../../../state/agentEventDispatch";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { AgentModelOption } from "../../../types/agent";

// 发现模型能力可以慢于侧栏打开。切换配置和重新拉取模型时，忽略前一次的迟到结果。
export function useOmniModels(fallback?: AgentModelOption[]) {
  const { workspace, agentStore } = useApp();
  const { activeProfileId: profile, settings } = workspace;
  const enabled =
    profile &&
    agentStore.activeEngine === "omni" &&
    settings.aiEnabled &&
    settings.aiModel &&
    isWailsDesktop();
  const scope = enabled
    ? JSON.stringify([
        profile,
        settings.aiProvider,
        settings.aiBaseUrl,
        settings.aiModel,
        settings.aiApiKeyMasked,
      ])
    : "";
  const [result, setResult] = useState<{
    scope: string;
    models?: AgentModelOption[];
  }>();
  useEffect(() => {
    if (!scope) return;
    let ticket = 0;
    const load = async () => {
      const request = ++ticket;
      try {
        const models = await AutomationModels(profile, "");
        if (ticket === request) setResult({ scope, models: models ?? [] });
      } catch {
        if (ticket === request) setResult({ scope });
      }
    };
    void load();
    const unsubscribe = onAgentEvent(AGENT_EVENT_MODELS_UPDATED, load);
    return () => {
      ticket++;
      unsubscribe();
    };
  }, [profile, scope]);
  if (!scope) return fallback;
  return result?.scope === scope ? result.models : undefined;
}
