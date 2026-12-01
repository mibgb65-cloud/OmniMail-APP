import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatTopicSummary } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatTopicSubbar({
  topics,
  totalMessages,
}: {
  topics: ChatTopicSummary[];
  totalMessages: number;
}) {
  const { t } = useI18n();
  const { viewport } = useApp();
  const chat = useChatView();
  if (topics.length === 0) return null;

  return (
    <div className="chat-topic-subbar">
      <div className="chat-topic-filter-bar">
        <button
          type="button"
          className={`chat-topic-chip${chat.topicFilter === null ? " is-active" : ""}`}
          onClick={() => chat.setTopicFilter(null)}
        >
          <span>{t("chat.topicAll")}</span>
          <span className="chat-topic-chip-count">{totalMessages}</span>
        </button>
        {topics.map((tp) => (
          <button
            key={tp.topicKey}
            type="button"
            className={`chat-topic-chip${chat.topicFilter === tp.topicKey ? " is-active" : ""}`}
            onClick={() =>
              chat.setTopicFilter(
                chat.topicFilter === tp.topicKey ? null : tp.topicKey,
              )
            }
          >
            <span className="truncate"># {tp.subject}</span>
            <span className="chat-topic-chip-count">{tp.messageCount}</span>
          </button>
        ))}
      </div>

      {viewport === "wide" && chat.stripQuotesEnabled && (
        <span className="chat-quote-shield-pill">
          <Icon name="shield" size={13} />
          <span>{t("chat.quoteStripShield")}</span>
        </span>
      )}
    </div>
  );
}
