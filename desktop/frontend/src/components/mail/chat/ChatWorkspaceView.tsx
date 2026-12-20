import { Activity, useEffect } from "react";
import { useChatView } from "../../../state/ChatViewContext";
import { ChatContextSidebar } from "./ChatContextSidebar";
import { ChatListPane } from "./ChatListPane";
import { ChatStreamPane } from "./ChatStreamPane";

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName.toLowerCase();
  return (
    tag === "input" ||
    tag === "textarea" ||
    tag === "select" ||
    target.isContentEditable
  );
}

export function ChatWorkspaceView({
  readOnlyExit = false,
  composing = false,
}: {
  readOnlyExit?: boolean;
  composing?: boolean;
}) {
  const chat = useChatView();

  useEffect(() => {
    if (readOnlyExit || composing) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        if (chat.scheduleOpen) {
          chat.setScheduleOpen(false);
          return;
        }
        if (chat.inlineAiOpen) {
          chat.setInlineAiOpen(false);
          return;
        }
        if (chat.inChatSearchOpen) {
          chat.setInChatQuery("");
          chat.setInChatSearchOpen(false);
        }
        return;
      }

      if (isEditableElement(e.target) || e.ctrlKey || e.metaKey || e.altKey) {
        return;
      }

      const items = chat.listData.items;
      if ((e.key === "j" || e.key === "k") && items.length > 0) {
        e.preventDefault();
        const curIdx = items.findIndex(
          (it) => it.peerKey === chat.selectedPeerKey,
        );
        const step = e.key === "j" ? 1 : -1;
        const nextIdx =
          curIdx < 0 ? 0 : (curIdx + step + items.length) % items.length;
        chat.openConversation(items[nextIdx].peerKey);
        chat.setTopicFilter(null);
        return;
      }

      if (e.key === "r") {
        const box = document.querySelector<HTMLTextAreaElement>(
          ".chat-composer-textarea",
        );
        if (box) {
          e.preventDefault();
          box.focus();
        }
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [chat, composing, readOnlyExit]);

  return (
    <>
      <ChatListPane readOnlyExit={readOnlyExit} />
      <Activity mode={composing ? "hidden" : "visible"}>
        <ChatStreamPane />
        <ChatContextSidebar />
      </Activity>
    </>
  );
}
