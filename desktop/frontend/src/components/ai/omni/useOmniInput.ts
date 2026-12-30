import { useEffect, useEffectEvent, useState } from "react";
import { useApp } from "../../../state/AppContext";

export function useOmniInput(
  promptInput: string,
  setPromptInput: (text: string) => void,
) {
  const { workspace, agentStore } = useApp();
  const { activeEngine, activeSessionId, references: refs } = agentStore;
  const omni = activeEngine === "omni";
  const last = agentStore.activeTurns.at(-1);
  const resume =
    omni &&
    last?.status === "interrupted" &&
    last.progress?.omni &&
    /^(?:请?继续|continue|resume)[。.!！]*$/i.test(promptInput.trim())
      ? { id: last.id, seq: last.progress.omni.seq }
      : undefined;
  const paused =
    omni &&
    !resume &&
    !!last?.progress?.omni &&
    (last.status.startsWith("waiting_") || last.status === "interrupted");
  const handoff = refs?.handoff;
  const take = useEffectEvent(() => {
    if (!handoff) return;
    if (
      refs.takeHandoff() &&
      handoff.question.trim() &&
      handoff.question !== promptInput
    )
      setPromptInput(
        [promptInput, handoff.question].filter(Boolean).join("\n\n"),
      );
  });
  useEffect(() => {
    if (!omni || !handoff || agentStore.sessionLoad?.loading) return;
    const timer = window.setTimeout(() => {
      take();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [omni, handoff, agentStore.sessionLoad?.loading]);
  const [historyScope, setHistoryScope] = useState("");
  const current = omni && !refs?.excluded ? refs?.target() : undefined;
  const mailIds = (current?.references ?? [])
    .filter((item) => item.kind === "mail")
    .map((item) => item.id);
  if (
    !current?.references?.length &&
    current?.screen === "mail" &&
    current.selectedMailId
  )
    mailIds.push(current.selectedMailId);
  const showHistory =
    omni && !!workspace.settings.aiIncludeChatHistory && mailIds.length > 0;
  const scope = JSON.stringify([
    workspace.activeProfileId,
    activeSessionId,
    mailIds,
  ]);
  if (historyScope && (historyScope !== scope || !showHistory))
    setHistoryScope("");
  const includeChat = showHistory && scope === historyScope;
  const setIncludeChat = (value: boolean) =>
    setHistoryScope(value ? scope : "");
  const target = () => {
    if (refs?.selected.length) return refs.target();
    if (!omni) return;
    const live = refs?.target();
    if (!refs?.excluded && live) return live;
    return {
      profileId: workspace.activeProfileId,
      screen: "mail",
      references: [],
    };
  };

  return { target, paused, resume, showHistory, includeChat, setIncludeChat };
}
