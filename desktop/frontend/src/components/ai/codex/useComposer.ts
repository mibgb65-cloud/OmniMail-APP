import { useOmniInput } from "../omni/useOmniInput";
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
  const draftId = activeEngine + ":" + activeSessionId;
  const promptInput = drafts[draftId]?.text ?? "";
  const selectedSkillId = drafts[draftId]?.skill;
  const setPromptInput = (text: string) =>
    setDrafts((prev) => ({
      ...prev,
      [draftId]: { ...prev[draftId], text },
    }));
  const setSelectedSkillId = (skill?: string) =>
    setDrafts((prev) => ({
      ...prev,
      [draftId]: { ...prev[draftId], skill },
    }));
  const [choice, setChoice] = useState("");
  const [sending, setSending] = useState(false);
  const items = agentStore.items;
  const refs = agentStore.references;
  const { target, paused, showHistory, includeChat, setIncludeChat } =
    useOmniInput(promptInput, setPromptInput);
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
    runningTurn?.sessionId === activeSessionId &&
    (activeEngine === "codex" || activeEngine === "omni");
  const enqueue = () => {
    if (
      canQueue &&
      items.enqueue(
        promptInput,
        effort,
        model,
        target(),
        includeChat,
        selectedSkillId,
        activeEngine === "omni" ? agentStore.approval.mode : undefined,
      )
    ) {
      refs?.consume();
      setIncludeChat(false);
      setSelectedSkillId(undefined);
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
    if (paused) return false;
    const workspace = target();
    const ok = workspace
      ? await agentStore.sendTurn(text, skill, effort, {
          workspace,
          model,
          includeChat,
          approvalMode:
            activeEngine === "omni" ? agentStore.approval.mode : undefined,
        })
      : await agentStore.sendTurn(text, skill, effort);
    if (ok) {
      setIncludeChat(false);
      if (workspace) refs?.consume();
    }
    return ok;
  };
  const handleSend = async () => {
    if (paused || sending || agentStore.maintaining) return;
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
      if (activeEngine !== "omni") void agentStore.startLogin(activeEngine);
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
    paused,
    showHistory,
    includeChat,
    setIncludeChat,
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
