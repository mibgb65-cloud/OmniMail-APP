import { useLayoutEffect, useRef } from "react";
import type { useComposeStore } from "./useComposeStore";
import type { useMailStore } from "./useMailStore";
import type { useWorkspaceStore } from "./useWorkspaceStore";
import type { ChatViewMode } from "../types/chat";

export function useComposePane(
  workspace: ReturnType<typeof useWorkspaceStore>,
  mail: ReturnType<typeof useMailStore>,
  mailViewMode: ChatViewMode,
  { draft, updateDraft }: ReturnType<typeof useComposeStore>,
) {
  const composePaneOpen = Boolean(
    draft &&
    !draft.minimized &&
    workspace.settings.composeDisplayMode !== "popup",
  );
  const minimizeComposePane = () => {
    if (composePaneOpen) updateDraft({ minimized: true });
  };
  // 只跟随导航范围变化，后台刷新带来的默认选中项变化不应打断写信。
  const scope =
    workspace.screen === "mail"
      ? mailViewMode + ":" + mail.listScopeKey
      : workspace.screen;
  const draftId = composePaneOpen ? draft?.id : undefined;
  const previous = useRef({ scope, draftId });
  useLayoutEffect(() => {
    const last = previous.current;
    previous.current = { scope, draftId };
    if (draftId && last.draftId === draftId && last.scope !== scope) {
      updateDraft({ minimized: true });
    }
  }, [scope, draftId, updateDraft]);
  return { composePaneOpen, minimizeComposePane };
}
