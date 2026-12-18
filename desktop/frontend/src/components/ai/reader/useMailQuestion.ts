import { useEffect, useEffectEvent, useState, type RefObject } from "react";
import { useApp } from "../../../state/AppContext";

type Mode = "closed" | "open" | "minimized";

export function useMailQuestion(
  mailId: string,
  trigger: RefObject<HTMLButtonElement | null>,
) {
  const { workspace, aiStore, composeStore, viewport } = useApp();
  const [mode, setMode] = useState<Mode>("closed");
  const [text, setText] = useState("");
  const { aiEnabled } = workspace.settings;
  const waiting = aiStore.pendingMailId === mailId;
  const [submitted, setSubmitted] = useState<string>();
  if (waiting && submitted !== aiStore.pendingRequestId) {
    setSubmitted(aiStore.pendingRequestId);
    setText("");
  }
  const minimize = () => {
    setMode("minimized");
    trigger.current?.focus({ preventScroll: true });
  };
  const toggle = () => {
    if (mode === "open") minimize();
    else setMode("open");
  };
  const close = () => {
    if (waiting) aiStore.stopGeneration(mailId);
    setMode("closed");
    setText("");
    trigger.current?.focus({ preventScroll: true });
  };
  const shortcut = useEffectEvent((event: KeyboardEvent) => {
    if (
      event.defaultPrevented ||
      event.isComposing ||
      workspace.overlay.type !== "none" ||
      workspace.leftNavOpen ||
      (composeStore.draft && !composeStore.draft.minimized) ||
      (aiStore.aiOpen && viewport !== "wide")
    )
      return;
    if (
      event.altKey &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.shiftKey &&
      (event.code === "KeyA" || event.key.toLowerCase() === "a")
    ) {
      event.preventDefault();
      if (!event.repeat) toggle();
    } else if (event.key === "Escape" && mode === "open" && !event.repeat) {
      event.preventDefault();
      minimize();
    }
  });
  useEffect(() => {
    if (!aiEnabled || workspace.screen !== "mail") return;
    const listener = (e: KeyboardEvent) => shortcut(e);
    document.addEventListener("keydown", listener);
    return () => document.removeEventListener("keydown", listener);
  }, [aiEnabled, workspace.screen]);
  return { mode, toggle, minimize, close, text, setText, waiting };
}
