import { useEffect, useState } from "react";
import { useApp } from "../../../state/AppContext";
import {
  AGENT_EVENT_ACTIVITY,
  AGENT_EVENT_TURN_DELTA,
  onAgentEvent,
} from "../../../state/agentEventDispatch";
import type { AgentTurnDeltaEvent } from "../../../types/agent";
import { mergeActivity, type Activity } from "./activity";

export const showCompanion = "omnimail:agent:show-companion";
interface Timeline {
  session: string;
  turn: string;
  steps: Activity[];
  dismissed?: boolean;
}
export function useCompanion() {
  const { agentStore, workspace } = useApp();
  const profile = workspace.activeProfileId;
  const [timeline, setTimeline] = useState<Timeline>();
  const [expandedTurn, expandTurn] = useState("");
  const [selection, select] = useState({ turn: "", call: "" });
  const [hoverTurn, hoverOn] = useState("");
  const run = agentStore.runningTurn;
  const session = agentStore.activeSessionId;
  const assistant = [...agentStore.activeTurns]
    .reverse()
    .find((turn) => turn.role === "assistant");
  const id = assistant?.id;
  const expanded = !!id && expandedTurn === id;
  const pinned = selection.turn === id ? selection.call : "";
  const hover = !!id && hoverTurn === id;
  const setExpanded = (show: boolean) => expandTurn(show && id ? id : "");
  const setPinned = (call: string) => select({ turn: id || "", call });
  const setHover = (inside: boolean) => hoverOn(inside && id ? id : "");
  const visible =
    timeline?.session === session &&
    timeline?.turn === id &&
    !timeline?.dismissed;
  const turn = visible ? assistant : undefined;
  const running = turn?.status === "running";
  const waiting = agentStore.pendingPermissions.some(
    (item) => item.turnId === turn?.id,
  );
  useEffect(() => {
    const start = onAgentEvent<AgentTurnDeltaEvent>(
      AGENT_EVENT_TURN_DELTA,
      (event) => {
        if (
          event.profileId !== profile ||
          event.status !== "running" ||
          !event.turnId ||
          !event.sessionId
        )
          return;
        setTimeline((prev) =>
          prev?.turn === event.turnId
            ? prev
            : { session: event.sessionId, turn: event.turnId, steps: [] },
        );
      },
    );
    const activity = onAgentEvent<Activity>(AGENT_EVENT_ACTIVITY, (event) => {
      if (
        event.profileId !== profile ||
        !event.sessionId ||
        !event.turnId ||
        !event.callId
      )
        return;
      setTimeline((prev) => {
        if (
          prev &&
          (prev.turn !== event.turnId || prev.session !== event.sessionId)
        )
          return prev;
        return {
          session: event.sessionId,
          turn: event.turnId,
          dismissed: prev?.dismissed,
          steps: mergeActivity(prev?.steps ?? [], event),
        };
      });
    });
    return () => {
      start();
      activity();
    };
  }, [profile]);
  if (run && run.turnId !== timeline?.turn && run.sessionId === session) {
    setTimeline({ session: run.sessionId, turn: run.turnId, steps: [] });
  }
  useEffect(() => {
    const reopen = onAgentEvent<{ turnId: string }>(showCompanion, (event) => {
      if (!assistant || event.turnId !== id) return;
      setTimeline((prev) => {
        if (prev && prev.turn === assistant.id && prev.steps.length)
          return { ...prev, dismissed: false };
        const steps = assistant.toolTraces.slice(-64).map((trace, i) => ({
          profileId: profile,
          sessionId: session,
          turnId: assistant.id,
          callId: "history-" + i,
          tool: trace.toolName,
          status: trace.status,
          startedAt: assistant.createdAt,
        }));
        return { session, turn: assistant.id, steps };
      });
      select({ turn: assistant.id, call: "" });
      expandTurn(assistant.id);
    });
    return reopen;
  }, [assistant, id, profile, session]);
  useEffect(() => {
    if (!turn || running || expanded || hover) return;
    const timer = window.setTimeout(
      () =>
        setTimeline((prev) =>
          prev && prev.turn === id
            ? { ...prev, dismissed: true, steps: [] }
            : prev,
        ),
      8000,
    );
    return () => window.clearTimeout(timer);
  }, [turn, running, expanded, hover, id]);
  const steps = (timeline?.steps ?? []).map((item) =>
    !running && item.status === "running"
      ? { ...item, status: "interrupted" }
      : item,
  );
  const latest =
    (running &&
      [...steps].reverse().find((step) => step.status === "running")) ||
    steps.at(-1);
  const step = steps.find((item) => item.callId === pinned) ?? latest;
  const close = () => {
    setTimeline((prev) => prev && { ...prev, dismissed: true });
    setExpanded(false);
    setPinned("");
    setHover(false);
  };
  return {
    turn,
    run,
    steps,
    step,
    latest,
    waiting,
    expanded,
    setExpanded,
    pinned,
    setPinned,
    setHover,
    close,
  };
}
