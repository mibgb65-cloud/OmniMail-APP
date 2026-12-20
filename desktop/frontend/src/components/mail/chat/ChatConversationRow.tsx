import { ConversationAvatar } from "./ChatAvatar";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import type { ChatConversationItem } from "../../../types/chat";

export function ChatConversationRow({
  item,
  selected,
  onSelect,
}: {
  item: ChatConversationItem;
  selected: boolean;
  onSelect: () => void;
}) {
  const { t } = useI18n();
  const isMuted = item.kind === "automated";

  const rawSnippet = (item.snippet || item.latestSubject || "").trim();
  const strippedSnippet = rawSnippet.replace(/^(你[:：]|You:\s*)/i, "");
  const snippetText =
    item.latestDirection === "out" &&
    strippedSnippet &&
    !strippedSnippet.startsWith("↑")
      ? `${t("chat.outPrefix")}${strippedSnippet}`
      : strippedSnippet;

  return (
    <Button
      variant="plain"
      className={`chat-conv-row${selected ? " is-selected" : ""}${item.unreadCount > 0 ? " is-unread" : ""}${isMuted ? " is-muted" : ""}`}
      onClick={onSelect}
      aria-current={selected ? "true" : undefined}
    >
      <div className="chat-conv-avatar-wrap">
        <ConversationAvatar item={item} className="chat-conv-avatar" />
      </div>
      <div className="chat-conv-main">
        <div className="chat-conv-top">
          <span className="chat-conv-name truncate" title={item.displayName}>
            {item.displayName}
          </span>
          <span className="chat-conv-time">{item.timeText}</span>
        </div>

        <div className="chat-conv-bottom">
          <div className="chat-conv-snippet truncate">{snippetText}</div>
          {item.unreadCount > 0 && (
            <span
              className={`chat-conv-unread-pill${isMuted ? " is-muted" : ""}`}
            >
              {item.unreadCount > 99 ? "99+" : item.unreadCount}
            </span>
          )}
        </div>
      </div>
    </Button>
  );
}
