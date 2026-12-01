import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";

export function ChatContextSharedAndPrefs({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const chat = useChatView();

  return (
    <>
      <div className="chat-ctx-section">
        <div className="chat-ctx-section-head">
          <h4>
            {t("chat.sharedFilesTitle", {
              count: detail.sharedAttachments.length,
            })}
          </h4>
        </div>
        {detail.sharedAttachments.length === 0 ? (
          <p className="chat-ctx-empty-hint">{t("chat.sharedFilesEmpty")}</p>
        ) : (
          <div className="chat-ctx-file-list">
            {detail.sharedAttachments.slice(0, 8).map((att) => (
              <button
                key={att.id}
                type="button"
                className="chat-ctx-file-row"
                onClick={() => void mailApi.openAttachment(att.id)}
              >
                <span className={`chat-att-ext is-${att.kind}`}>
                  {(att.ext || att.kind || "FILE")
                    .replace(/^\./, "")
                    .toUpperCase()}
                </span>
                <span className="chat-ctx-file-meta">
                  <strong className="truncate">{att.name}</strong>
                  <span>{att.sizeText}</span>
                </span>
              </button>
            ))}
          </div>
        )}
      </div>

      {detail.topics.length > 0 && (
        <div className="chat-ctx-section">
          <div className="chat-ctx-section-head">
            <h4>{t("chat.topicsTitle", { count: detail.topics.length })}</h4>
          </div>
          <div className="chat-ctx-topic-list">
            {detail.topics.map((tp) => {
              const active = chat.topicFilter === tp.topicKey;
              return (
                <button
                  key={tp.topicKey}
                  type="button"
                  className={`chat-ctx-topic-row${active ? " is-active" : ""}`}
                  onClick={() =>
                    chat.setTopicFilter(active ? null : tp.topicKey)
                  }
                >
                  <span className="truncate">{tp.subject}</span>
                  <span className="chat-ctx-topic-count">
                    {tp.messageCount}
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      )}

      <div className="chat-ctx-section">
        <div className="chat-ctx-section-head">
          <h4>{t("chat.prefsTitle")}</h4>
        </div>
        <div className="chat-ctx-pref-list">
          <button
            type="button"
            role="switch"
            aria-checked={chat.stripQuotesEnabled}
            className="chat-ctx-pref-row"
            onClick={() => chat.setStripQuotesEnabled(!chat.stripQuotesEnabled)}
          >
            <span>{t("chat.prefStripQuotes")}</span>
            <span
              className={`chat-switch-track${chat.stripQuotesEnabled ? " is-on" : ""}`}
              aria-hidden="true"
            >
              <span className="chat-switch-thumb" />
            </span>
          </button>

          <button
            type="button"
            role="switch"
            aria-checked={chat.vipPinBoost}
            className="chat-ctx-pref-row"
            onClick={() => chat.setVipPinBoost(!chat.vipPinBoost)}
          >
            <span>{t("chat.prefVipBoost")}</span>
            <span
              className={`chat-switch-track${chat.vipPinBoost ? " is-on" : ""}`}
              aria-hidden="true"
            >
              <span className="chat-switch-thumb" />
            </span>
          </button>
        </div>
      </div>
    </>
  );
}
