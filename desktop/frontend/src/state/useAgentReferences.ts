import { useState } from "react";
import { t } from "../i18n";
import type { AgentWorkspaceSnapshot } from "../types/agent";
import {
  referenceKey,
  referenceSnapshot,
  type ReferenceOption,
} from "../components/ai/references/targets";

interface Options {
  profile: string;
  engine: string;
  session: string;
  locked: boolean;
  snapshot: () => AgentWorkspaceSnapshot;
  open: () => void;
  onLimit: (message: string) => void;
}

// 在侧栏挂载前即可添加。首次加载会话时把待处理的引用交给恢复的会话。
export function useAgentReferences({
  profile,
  engine,
  session,
  locked,
  snapshot,
  open,
  onLimit,
}: Options) {
  const owner = JSON.stringify([profile, locked]);
  const key = JSON.stringify([engine, session]);
  const initial = JSON.stringify([engine, ""]);
  const [state, setState] = useState<{
    owner: string;
    bySession: Record<string, ReferenceOption[]>;
  }>({ owner, bySession: {} });
  const [focus, setFocus] = useState(0);
  const [handoff, setHandoff] = useState<{
    owner: string;
    question: string;
    source: ReferenceOption;
    id: string;
  }>();
  const [detached, setDetached] = useState("");
  const detachedKey = JSON.stringify([owner, key]);
  const transfer = (question: string, source: ReferenceOption) => {
    if (locked) return;
    setHandoff({ owner, question, source, id: crypto.randomUUID() });
    open();
  };
  const detach = () => setDetached(detachedKey);
  const excluded = detached === detachedKey;
  if (state.owner !== owner) setState({ owner, bySession: {} });
  const selected = state.owner === owner ? (state.bySession[key] ?? []) : [];
  if (handoff && handoff.owner !== owner) setHandoff(undefined);

  if (state.owner === owner && session && state.bySession[initial]?.length) {
    const next = {
      ...state.bySession,
      [key]: [...selected, ...state.bySession[initial]],
    };
    delete next[initial];
    setState({ owner, bySession: next });
  }
  const change = (fn: (items: ReferenceOption[]) => ReferenceOption[]) =>
    setState((prev) => {
      if (prev.owner !== owner) return prev;
      const items = prev.bySession[key] ?? [];
      return { ...prev, bySession: { ...prev.bySession, [key]: fn(items) } };
    });
  const add = (item: ReferenceOption, activate = false) => {
    if (locked) return false;
    setDetached("");
    if (
      selected.length >= 64 &&
      !selected.some((x) => referenceKey(x) === referenceKey(item))
    ) {
      onLimit(t("collab.tooMany"));
      return false;
    }
    change((items) =>
      items.some((x) => referenceKey(x) === referenceKey(item))
        ? items
        : [...items, { ...item }],
    );
    if (activate) {
      open();
      setFocus((n) => n + 1);
    }
    return true;
  };
  const remove = (item: ReferenceOption) => {
    if (engine === "omni" && selected.length === 1) detach();
    change((items) =>
      items.filter((x) => referenceKey(x) !== referenceKey(item)),
    );
  };
  // 首次提交确认时，临时引用可能已迁入新建的会话。按本次提交的对象清理，保留随后新增的引用。
  const consume = () => {
    if (!selected.length) return;
    const sent = new Set(selected);
    setState((prev) => {
      if (prev.owner !== owner) return prev;
      const bySession = { ...prev.bySession };
      for (const [id, items] of Object.entries(bySession)) {
        if (items.some((item) => sent.has(item)))
          bySession[id] = items.filter((item) => !sent.has(item));
      }
      return { ...prev, bySession };
    });
  };
  const target = () => referenceSnapshot(snapshot(), selected);
  const takeHandoff = () => {
    if (handoff?.owner !== owner || engine !== "omni") return;
    const accepted = add(handoff.source);
    if (accepted) setFocus((n) => n + 1);
    setHandoff(undefined);
    return accepted;
  };
  return {
    selected,
    add,
    remove,
    consume,
    target,
    focus,
    handoff,
    transfer,
    takeHandoff,
    detach,
    excluded,
    follow: () => setDetached(""),
  };
}
