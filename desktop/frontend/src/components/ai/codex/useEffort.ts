import { useMemo, useState } from "react";
import { useApp } from "../../../state/AppContext";
import { useOmniModel } from "../omni/useOmniModel";

function loadChoice(key: string) {
  try {
    return key ? (window.localStorage.getItem(key) ?? "") : "";
  } catch {
    return "";
  }
}

export function useEffort(model: string) {
  const { workspace, agentStore } = useApp();
  const { activeEngine, activeEngineStatus: engine } = agentStore;
  const option = engine?.models?.find(
    (option) => option.id === (model || engine.defaultModel),
  );
  const current = useOmniModel(option);
  const omni = activeEngine === "omni";
  const efforts =
    omni || activeEngine === "codex" ? (current?.efforts ?? []) : [];
  const key =
    omni && current
      ? "omni.effort." +
        JSON.stringify([
          workspace.activeProfileId,
          workspace.settings.aiProvider,
          current.id,
        ])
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
