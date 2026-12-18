import { useState } from "react";
import {
  SteerTurn,
  SteerWithReferences,
} from "../../../../bindings/omnimail/services/agentservice";
import { useApp } from "../../../state/AppContext";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { getSelectedEngineModel } from "../../../state/agentTurnMerge";
import type { AgentSkillMeta } from "../../../types/agent";

export function useComposer() {
  const { agentStore, workspace, toastStore } = useApp();
  const { t } = useI18n();
  const {
    activeEngine,
    activeEngineStatus: engine,
    runningTurn,
    activeSessionId,
  } = agentStore;
  const [drafts, setDrafts] = useState<
    Record<string, { text?: string; skill?: string }>
  >({});
  const promptInput = drafts[activeSessionId]?.text ?? "";
  const selectedSkillId = drafts[activeSessionId]?.skill;
  const setPromptInput = (text: string) =>
    setDrafts((prev) => ({
      ...prev,
      [activeSessionId]: { ...prev[activeSessionId], text },
    }));
  const setSelectedSkillId = (skill?: string) =>
    setDrafts((prev) => ({
      ...prev,
      [activeSessionId]: { ...prev[activeSessionId], skill },
    }));
  const [choice, setChoice] = useState("");
  const [sending, setSending] = useState(false);
  const items = agentStore.items;
  const refs = agentStore.references;
  const target = () => (refs?.selected.length ? refs.target() : undefined);
  const model = getSelectedEngineModel(workspace.settings, activeEngine);
  const current = engine?.models?.find(
    (m) => m.id === (model || engine.defaultModel),
  );
  const efforts = activeEngine === "codex" ? (current?.efforts ?? []) : [];
  const effort = efforts.includes(choice) ? choice : "";
  const running = agentStore.activeTurns.find(
    (x) => x.id === runningTurn?.turnId,
  );
  const canSteer = !!(
    runningTurn &&
    runningTurn.sessionId === activeSessionId &&
    running?.progress?.canSteer &&
    !running?.progress?.questions?.length
  );
  const canQueue =
    runningTurn?.sessionId === activeSessionId && activeEngine === "codex";
  const enqueue = () => {
    if (canQueue && items.enqueue(promptInput, effort, model, target())) {
      refs?.consume();
      setPromptInput("");
    }
  };
  const handleSelectSkill = (skill: AgentSkillMeta) => {
    setSelectedSkillId(skill.id);
    if (promptInput.trimStart().startsWith("/")) {
      const rest = promptInput.trimStart().replace(/^\/\S*\s*/, "");
      setPromptInput(rest);
    }
  };

  const sendWithReferences = async (text: string, skill?: string) => {
    const workspace = target();
    const ok = workspace
      ? await agentStore.sendTurn(text, skill, effort, { workspace, model })
      : await agentStore.sendTurn(text, skill, effort);
    if (ok && workspace) refs.consume();
    return ok;
  };
  const handleSend = async () => {
    if (sending || agentStore.maintaining) return;
    if (runningTurn) {
      if (!canSteer || !promptInput.trim()) return;
      setSending(true);
      try {
        const snapshot = target();
        if (snapshot)
          await SteerWithReferences(
            runningTurn.turnId,
            promptInput.trim(),
            snapshot,
          );
        else await SteerTurn(runningTurn.turnId, promptInput.trim());
        refs?.consume();
        setPromptInput("");
        toastStore.pushToast({ tone: "success", title: t("codexUi.steered") });
      } catch (err) {
        toastStore.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      } finally {
        setSending(false);
      }
      return;
    }
    const raw = promptInput.trim();
    if (/^\/(login|auth)(\s|$)/i.test(raw)) {
      setPromptInput("");
      setSelectedSkillId(undefined);
      void agentStore.startLogin(activeEngine);
      return;
    }
    let skillId = selectedSkillId;
    if (!skillId && raw.startsWith("/")) {
      const token = raw.slice(1).split(/\s+/)[0]?.toLowerCase();
      if (token) skillId = token;
    }
    const finalPrompt = raw || (skillId ? `/${skillId}` : "");
    if (!finalPrompt) return;
    setSending(true);
    const sent = await sendWithReferences(finalPrompt, skillId);
    setSending(false);
    if (!sent) return;
    setPromptInput("");
    setSelectedSkillId(undefined);
  };

  return {
    items,
    canQueue,
    enqueue,
    promptInput,
    setPromptInput,
    selectedSkillId,
    setSelectedSkillId,
    handleSelectSkill,
    handleSend,
    sendWithReferences,
    model,
    effort,
    efforts,
    setChoice,
    canSteer,
    sending,
  };
}
