import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { openOriginalMailFromChat } from "../../../state/openOriginalMailFromChat";
import { useCompanion } from "./useCompanion";
import { companionFrame } from "./companionFrame";
import { useNativeCompanion } from "./useNativeCompanion";
import { InlineCompanion } from "./CompanionPanel";

export function AgentCompanion() {
  const state = useCompanion();
  const {
    agentStore,
    aiStore,
    workspace,
    viewport,
    mailStore,
    setMailViewMode,
  } = useApp();
  const { lang } = useI18n();
  const profile = workspace.activeProfileId;
  const lookup = useRef<AbortController | null>(null);
  useEffect(() => () => lookup.current?.abort(), [profile]);
  const [stopping, setStopping] = useState("");
  const { turn, run, step, close, setExpanded, setHover, setPinned } = state;
  const view = companionFrame(
    state,
    agentStore.activeEngine,
    workspace.settings.theme,
    lang,
    profile,
    stopping === turn?.id,
  );

  function locate() {
    if (!step?.mailId) return;
    const controller = new AbortController();
    lookup.current?.abort();
    lookup.current = controller;
    void openOriginalMailFromChat({
      target: { id: step.mailId },
      mailStore,
      setViewMode: setMailViewMode,
      setScreen: workspace.setScreen,
      setCompactView: workspace.setCompactView,
      signal: controller.signal,
    });
    setHover(false);
    if (viewport !== "wide") aiStore.setAiOpen(false);
    setExpanded(false);
  }

  function act(action: string, callId = "") {
    if (!turn) return;
    switch (action) {
      case "enter":
      case "leave":
        setHover(action === "enter");
        break;
      case "expand":
      case "collapse":
        setHover(false);
        setExpanded(action === "expand");
        break;
      case "pin":
        setPinned(callId);
        break;
      case "close":
        close();
        break;
      case "locate":
        if (step?.callId === callId) locate();
        break;
      case "chat":
        setHover(false);
        aiStore.setAiOpen(true);
        setExpanded(false);
        document.getElementById("global-agent-toggle")?.focus();
        break;
      case "stop":
        if (stopping || run?.turnId !== turn.id) return;
        setStopping(turn.id);
        void agentStore.cancelActiveTurn().finally(() => setStopping(""));
        break;
    }
  }
  const native = useNativeCompanion(view, act);
  return view && !native ? (
    <InlineCompanion
      key={view.turnId}
      view={view}
      act={act}
      title={state.latest?.title}
    />
  ) : null;
}
