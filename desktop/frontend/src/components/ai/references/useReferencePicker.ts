import {
  useEffect,
  useId,
  useState,
  type KeyboardEvent,
  type RefObject,
} from "react";
import { useApp } from "../../../state/AppContext";
import { activeMention, type ReferenceOption } from "./targets";
import { useReferenceOptions } from "./useReferenceOptions";

export function useReferencePicker(
  input: RefObject<HTMLTextAreaElement | null>,
  text: string,
  change: (next: string) => void,
) {
  const { agentStore, aiStore } = useApp();
  const references = agentStore?.references;
  const omni = agentStore?.activeEngine === "omni";
  const [owner, setOwner] = useState(agentStore?.activeSessionId);
  const [mention, setMention] = useState<ReturnType<typeof activeMention>>();
  const [index, setIndex] = useState(0);
  const [browse, setBrowse] = useState(false);
  const [anchor, setAnchor] = useState<{ start: number; end: number }>();
  const listId = useId();
  const options = useReferenceOptions(
    mention?.query ?? (browse ? "" : undefined),
  );
  const open = !!(
    references &&
    (mention || browse) &&
    aiStore?.aiOpen !== false
  );
  const selected = Math.min(index, Math.max(0, options.items.length - 1));
  const close = () => {
    setMention(undefined);
    setBrowse(false);
    setAnchor(undefined);
    setIndex(0);
  };
  if (owner !== agentStore?.activeSessionId) {
    setOwner(agentStore?.activeSessionId);
    close();
  }
  const inspect = (el: HTMLTextAreaElement) => {
    const token = activeMention(el.value, el.selectionStart);
    if (
      anchor &&
      el.selectionStart >= anchor.start &&
      el.value.slice(0, anchor.start) === text.slice(0, anchor.start)
    ) {
      const query = el.value.slice(anchor.start, el.selectionStart);
      if (!/[\n\r@＠]/.test(query) && Array.from(query).length <= 128) {
        setMention({ start: anchor.start, end: el.selectionStart, query });
        setIndex(0);
        return;
      }
    }
    setAnchor(undefined);
    setMention(token);
    setBrowse(false);
    setIndex(0);
  };
  const pick = (item: ReferenceOption) => {
    if (!references.add(item)) return;
    if (mention) change(text.slice(0, mention.start) + text.slice(mention.end));
    else if (anchor && anchor.start !== anchor.end)
      change(text.slice(0, anchor.start) + text.slice(anchor.end));
    close();
    requestAnimationFrame(() => {
      const el = input.current;
      el?.focus();
      if (mention) el?.setSelectionRange(mention.start, mention.start);
    });
  };
  useEffect(() => {
    if (!open) return;
    const outside = (e: Event) => {
      const node = e.target as Node;
      if (
        !document.getElementById(listId + "-host")?.contains(node) &&
        node !== input.current
      )
        close();
    };
    document.addEventListener("pointerdown", outside, true);
    document.addEventListener("focusin", outside, true);
    return () => {
      document.removeEventListener("pointerdown", outside, true);
      document.removeEventListener("focusin", outside, true);
    };
  }, [open, input, listId]);
  useEffect(() => {
    if (open)
      document
        .getElementById(listId + "-" + selected)
        ?.scrollIntoView?.({ block: "nearest" });
  }, [listId, open, selected]);
  useEffect(() => {
    if (references?.focus && aiStore?.aiOpen) input.current?.focus();
  }, [input, references?.focus, aiStore?.aiOpen]);
  const showSharing = omni && browse && !mention?.query;
  const finish = () => {
    close();
    input.current?.focus({ preventScroll: true });
  };
  const onMenuKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "Tab" && !e.shiftKey) {
      const buttons = e.currentTarget.querySelectorAll(".omni-sharing button");
      if (e.target !== buttons[buttons.length - 1]) return;
    } else if (e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    finish();
  };
  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (!open) return false;
    if (e.shiftKey && e.key === "Enter") {
      close();
      return false;
    }
    if (e.nativeEvent.isComposing || e.keyCode === 229) return true;
    if (!["ArrowDown", "ArrowUp", "Enter", "Escape", "Tab"].includes(e.key))
      return false;
    if (e.key === "Tab") {
      const first = document
        .getElementById(listId + "-host")
        ?.querySelector<HTMLButtonElement>(".omni-sharing button");
      if (first && !e.shiftKey) {
        e.preventDefault();
        first.focus();
        return true;
      }
      close();
      return false;
    }
    e.preventDefault();
    e.stopPropagation();
    if (e.key === "Escape") close();
    else if (e.key === "Enter") {
      const row = options.items[selected];
      if (row) pick(row);
    } else
      setIndex(
        (selected + (e.key === "ArrowDown" ? 1 : -1) + options.items.length) %
          Math.max(1, options.items.length),
      );
    return true;
  };
  return {
    references,
    omni,
    showSharing,
    finish,
    onMenuKeyDown,
    open,
    inspect,
    onKeyDown,
    options,
    index: selected,
    pick,
    close,
    listId,
    toggle: () => {
      if (open) close();
      else {
        const el = input.current;
        if (!el) return;
        setAnchor({ start: el.selectionStart, end: el.selectionEnd });
        setBrowse(true);
        el.focus();
      }
    },
  };
}
