import { useEffect, useRef, useState } from "react";
import type { AgentTurn, AgentWorkspaceSnapshot } from "../types/agent";
import type { RunningTurnRef } from "./useAgentTurnStreamEvents";

export interface QueuedContext {
  model: string;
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
  const submitting = useRef(false);
  if (profile !== owner) {
    setOwner(profile);
    setEntries([]);
    setPaused({});
  }
  const queue = entries.filter((entry) => entry.session === session);
  const next = queue[0];
  const stopped = last?.status === "failed" || last?.status === "interrupted";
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
      profile !== owner
    )
      return;
    if (blocked) return;
    submitting.current = true;
    void send(next.text, undefined, next.effort, next).then((ok) => {
      submitting.current = false;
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
  ) => {
    if (
      !running ||
      running.engine !== "codex" ||
      running.sessionId !== session ||
      !text.trim() ||
      !snapshot
    )
      return false;
    const entry = {
      id: crypto.randomUUID(),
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
