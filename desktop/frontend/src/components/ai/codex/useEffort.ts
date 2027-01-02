import { useMemo, useState } from "react";
import { useApp } from "../../../state/AppContext";
import type { AgentModelOption } from "../../../types/agent";

function loadChoice(key: string) {
  try {
    return key ? (window.localStorage.getItem(key) ?? "") : "";
  } catch {
    return "";
  }
}

export function useEffort(model: string, models?: AgentModelOption[]) {
  const { workspace, agentStore } = useApp();
  const { activeEngine, activeEngineStatus: engine } = agentStore;
  const current = models?.find(
    (option) => option.id === (model || engine?.defaultModel),
  );
  const omni = activeEngine === "omni";
  const isCodeBuddy = activeEngine === "codebuddy";
  const rawEfforts =
    omni || activeEngine === "codex" || isCodeBuddy
      ? (current?.efforts ?? [])
      : [];
  // WorkBuddy 单档模型（如仅支持 high）沿用默认即可，仅在提供多档时展示选择器。
  const efforts = isCodeBuddy && rawEfforts.length <= 1 ? [] : rawEfforts;
  const key =
    omni && current
      ? "omni.effort." +
        JSON.stringify([
          workspace.activeProfileId,
          workspace.settings.aiProvider,
          current.id,
        ])
      : isCodeBuddy && current
        ? "codebuddy.effort." +
          JSON.stringify([workspace.activeProfileId, current.id])
        : "";
  const saved = useMemo(() => loadChoice(key), [key]);
  const [choices, setChoices] = useState<Record<string, string>>({});
  const scope = key || activeEngine;
  const choice = choices[scope] ?? saved;
  const effort = efforts.includes(choice) ? choice : "";

  function setChoice(value: string) {
    if (value && !efforts.includes(value)) return;
    setChoices((prev) => ({ ...prev, [scope]: value }));
    if (!key) return;
    try {
      if (value) window.localStorage.setItem(key, value);
      else window.localStorage.removeItem(key);
    } catch {
      // 本地存储受限时，本次打开的侧栏仍然沿用所选档位。
    }
  }
  return { effort, efforts, setChoice, defaultEffort: current?.defaultEffort };
}
