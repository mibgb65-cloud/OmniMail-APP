import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

export function ChatContextSharedAndPrefs({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const chat = useChatView();
  const { groupSuggestion } = detail;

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
            {detail.sharedAttachments.slice(0, 8).map((att) => {
              const vis = resolveAttachmentVisual(att.kind, att.ext);
              return (
                <div key={att.id} className="chat-ctx-file-row">
                  <button
                    type="button"
                    className="chat-ctx-file-open"
                    onClick={() => void mailApi.openAttachment(att.id)}
                  >
                    <span
                      className={`chat-att-icon-tile is-sm is-${vis.tone}`}
                      aria-hidden="true"
                    >
                      <Icon name={vis.icon} size={14} />
                    </span>
                    <span className="chat-ctx-file-meta">
                      <strong className="truncate">{att.name}</strong>
                      <span>
                        {vis.extLabel} · {att.sizeText}
                      </span>
                    </span>
                  </button>
                  <button
                    type="button"
                    className="chat-att-icon-btn"
                    aria-label={t("chat.saveAttachment")}
                    title={t("chat.saveAttachment")}
                    onClick={() =>
                      void mailApi.saveAttachmentAs(att.id).then((saved) => {
                        if (saved) {
                          toastStore.pushToast({
                            tone: "success",
                            title: `${att.name} → ${saved}`,
                          });
                        }
                      })
                    }
                  >
                    <Icon name="download" size={13} />
                  </button>
                </div>
              );
            })}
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
                  <span className="truncate"># {tp.subject}</span>
                  <span className="chat-ctx-topic-count">
                    {t("chat.topicCountUnit", { count: tp.messageCount })}
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      )}

      {groupSuggestion && (
        <div className="chat-ctx-suggest-card">
          <div className="chat-ctx-suggest-top">
            <div className="row" style={{ gap: 5 }}>
              <Icon name="sparkle" size={13} />
              <span className="chat-ctx-suggest-badge">
                {t("chat.groupSuggestBadge")}
              </span>
            </div>
            <div className="chat-ctx-suggest-avatars">
              {groupSuggestion.members.slice(0, 4).map((m) => (
                <span
                  key={m.email}
                  className={`chat-group-mini-avatar avatar-tone-${m.avatarTone}`}
                  title={`${m.name} <${m.email}>`}
                >
                  {m.avatarText}
                </span>
              ))}
            </div>
          </div>
          <p className="chat-ctx-suggest-reason">
            {groupSuggestion.reasonText}
          </p>
          <button
            type="button"
            className="chat-ctx-suggest-btn"
            onClick={() => chat.startGroupFromSuggestion(groupSuggestion)}
          >
            {t("chat.groupSuggestAction", { title: groupSuggestion.title })}
          </button>
        </div>
      )}
    </>
  );
}
