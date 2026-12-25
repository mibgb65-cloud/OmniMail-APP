import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type {
  AgentTurn,
  AgentWorkspaceSnapshot,
  OmniApprovalMode,
} from "../types/agent";
import type { RunningTurnRef } from "./useAgentTurnStreamEvents";

export interface QueuedContext {
  model: string;
  approvalMode?: OmniApprovalMode;
  includeChat?: boolean;
  skill?: string;
  id?: string;
  workspace: AgentWorkspaceSnapshot;
}
interface Entry extends QueuedContext {
  id: string;
  session: string;
  text: string;
  effort: string;
}
interface Options {
  profile: string;
  session: string;
  running: RunningTurnRef | null;
  maintaining: boolean;
  last?: AgentTurn;
  snapshot?: () => AgentWorkspaceSnapshot;
  send: (
    prompt: string,
    skill?: string,
    effort?: string,
    queued?: QueuedContext,
  ) => Promise<boolean>;
}

export function useAgentQueue({
  profile,
  session,
  running,
  maintaining,
  last,
  snapshot,
  send,
}: Options) {
  const [owner, setOwner] = useState(profile);
  const [entries, setEntries] = useState<Entry[]>([]);
  const [paused, setPaused] = useState<Record<string, string>>({});
  const submitting = useRef("");
  useLayoutEffect(() => {
    submitting.current = "";
  }, [profile]);
  if (profile !== owner) {
    setOwner(profile);
    setEntries([]);
    setPaused({});
  }
  const queue = entries.filter((entry) => entry.session === session);
  const next = queue[0];
  const stopped =
    !!last?.progress?.omni?.partial ||
    last?.status === "cancelled" ||
    last?.status === "failed" ||
    last?.status === "interrupted";
  const blocked =
    paused[session] === "paused" || (stopped && paused[session] !== last.id);
  if (
    next &&
    stopped &&
    paused[session] !== "paused" &&
    paused[session] !== last.id
  ) {
    setPaused((prev) => ({ ...prev, [session]: "paused" }));
  }
  const remove = (id: string) =>
    setEntries((prev) => prev.filter((entry) => entry.id !== id));
  useEffect(() => {
    if (
      !next ||
      maintaining ||
      running ||
      submitting.current ||
      !last ||
      last.status === "running" ||
      last.status.startsWith("waiting_") ||
      (last.status === "interrupted" && last.progress?.omni) ||
      profile !== owner
    )
      return;
    if (blocked) return;
    submitting.current = next.id;
    void send(next.text, next.skill, next.effort, next).then((ok) => {
      if (submitting.current !== next.id) return;
      submitting.current = "";
      if (ok) remove(next.id);
      else setPaused((prev) => ({ ...prev, [session]: "paused" }));
    });
  }, [
    next,
    blocked,
    last,
    session,
    maintaining,
    running,
    send,
    profile,
    owner,
  ]);
  const enqueue = (
    text: string,
    effort: string,
    model: string,
    target?: AgentWorkspaceSnapshot,
    includeChat?: boolean,
    skill?: string,
    approvalMode?: OmniApprovalMode,
  ) => {
    if (
      !running ||
      (running.engine !== "codex" && running.engine !== "omni") ||
      running.sessionId !== session ||
      !text.trim() ||
      !snapshot
    )
      return false;
    const entry = {
      id: crypto.randomUUID(),
      includeChat,
      approvalMode:
        running.engine === "omni" ? (approvalMode ?? "manual") : undefined,
      skill,
      text: text.trim(),
      effort,
      session,
      model,
      workspace: target ?? snapshot(),
    };
    setEntries((prev) => [...prev, entry]);
    return true;
  };
  const resume = () =>
    setPaused((prev) => ({ ...prev, [session]: last?.id ?? "" }));
  return { queue, enqueue, paused: blocked, resume, remove };
}
