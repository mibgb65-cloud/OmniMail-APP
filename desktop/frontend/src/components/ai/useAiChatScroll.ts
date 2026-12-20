import { useLayoutEffect, useRef } from "react";
import type { AgentTurn } from "../../types/agent";
import type { AiChatTurn } from "../../types/workspace";

export function useAiChatScroll(
  mailId: string | undefined,
  outgoing: string | undefined,
  latest: AiChatTurn | undefined,
  visible: boolean,
) {
  const viewport = useRef<HTMLDivElement>(null);
  const follow = useRef(true);
  const previous = useRef({ mailId, outgoing });

  useLayoutEffect(() => {
    const el = viewport.current;
    if (!el || !visible) return;
    if (previous.current.mailId !== mailId) {
      el.scrollTop = 0;
      follow.current = true;
    }
    if (outgoing && previous.current.outgoing !== outgoing)
      follow.current = true;
    previous.current = { mailId, outgoing };
    if (follow.current) el.scrollTop = el.scrollHeight;
  }, [mailId, outgoing, latest, visible]);

  return {
    ref: viewport,
    onScroll: () => {
      const el = viewport.current;
      if (el)
        follow.current = el.scrollHeight - el.scrollTop - el.clientHeight <= 24;
    },
  };
}

export function useAgentStreamScroll(
  sessionId: string,
  runningTurnId: string | undefined,
  latest: AgentTurn | undefined,
) {
  const viewport = useRef<HTMLDivElement>(null);
  const follow = useRef(true);
  const prev = useRef({ sessionId, runningTurnId });

  useLayoutEffect(() => {
    const el = viewport.current;
    if (!el) return;
    if (prev.current.sessionId !== sessionId) {
      follow.current = true;
    }
    if (runningTurnId && prev.current.runningTurnId !== runningTurnId) {
      follow.current = true;
    }
    prev.current = { sessionId, runningTurnId };
    if (follow.current) el.scrollTop = el.scrollHeight;
  }, [
    sessionId,
    runningTurnId,
    latest?.id,
    latest?.content,
    latest?.reasoningText,
    latest?.toolTraces.length,
    latest?.status,
  ]);

  return {
    ref: viewport,
    onScroll: () => {
      const el = viewport.current;
      if (el)
        follow.current = el.scrollHeight - el.scrollTop - el.clientHeight <= 48;
    },
  };
}
