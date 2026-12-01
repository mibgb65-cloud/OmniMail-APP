import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function ChatStreamHeader({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { mailStore } = useApp();
  const chat = useChatView();
  const { conversation, topics } = detail;
  const isGroup = conversation.kind === "group";
  const aliasTotal = 1 + conversation.alternateEmails.length;

  return (
    <header className="chat-stream-header">
      <div className="chat-stream-header-top">
        <div className="chat-stream-identity">
          {isGroup &&
          conversation.groupAvatars &&
          conversation.groupAvatars.length > 1 ? (
            <div className="chat-group-avatar-grid" aria-hidden="true">
              {conversation.groupAvatars.slice(0, 4).map((m) => (
                <span
                  key={m.email}
                  className={`chat-group-mini-avatar avatar-tone-${m.avatarTone}`}
                >
                  {m.avatarText}
                </span>
              ))}
            </div>
          ) : (
            <div
              className={`avatar avatar-tone-${conversation.avatarTone} chat-stream-avatar`}
            >
              {conversation.avatarText}
            </div>
          )}

          <div className="chat-stream-title-block">
            <div className="row" style={{ gap: 8, minWidth: 0 }}>
              <h2 className="chat-stream-title truncate">
                {conversation.displayName}
              </h2>
              {isGroup ? (
                <span className="chat-header-pill">
                  {t("chat.groupMembersBadge", {
                    count: conversation.participantCount,
                  })}
                </span>
              ) : (
                aliasTotal > 1 && (
                  <span className="chat-header-pill is-brand">
                    {t("chat.aliasMergedBadge", { count: aliasTotal })}
                  </span>
                )
              )}
              {conversation.accountTags.map((tag) => (
                <span key={tag} className="chat-conv-acc-tag">
                  {tag}
                </span>
              ))}
            </div>
            <p className="chat-stream-subtitle truncate">
              {conversation.subtitle || conversation.primaryEmail}
            </p>
          </div>
        </div>

        <div className="row" style={{ gap: 6, flexShrink: 0 }}>
          <Tooltip label={t("chat.searchInChatTip")}>
            <button
              type="button"
              className={`icon-btn icon-btn-bordered${chat.inChatSearchOpen ? " is-active" : ""}`}
              aria-label={t("chat.searchInChatTip")}
              onClick={() => {
                if (chat.inChatSearchOpen) chat.setInChatQuery("");
                chat.setInChatSearchOpen(!chat.inChatSearchOpen);
              }}
            >
              <Icon name="search" size={14} />
            </button>
          </Tooltip>
          {detail.defaultReplyMailId && (
            <Tooltip label={t("chat.openClassicReaderTip")}>
              <button
                type="button"
                className="icon-btn icon-btn-bordered"
                aria-label={t("chat.openClassicReaderTip")}
                onClick={() => {
                  mailStore.openMail(detail.defaultReplyMailId);
                  chat.setViewMode("list");
                }}
              >
                <Icon name="mail" size={14} />
              </button>
            </Tooltip>
          )}
          <Tooltip label={t("chat.toggleProfileTip")}>
            <button
              type="button"
              className={`icon-btn icon-btn-bordered${chat.profileSidebarOpen ? " is-active" : ""}`}
              aria-label={t("chat.toggleProfileTip")}
              onClick={() =>
                chat.setProfileSidebarOpen(!chat.profileSidebarOpen)
              }
            >
              <Icon name="users" size={14} />
            </button>
          </Tooltip>
        </div>
      </div>

      {chat.inChatSearchOpen && (
        <div className="chat-in-search-row">
          <Icon name="search" size={13} />
          <input
            type="text"
            className="chat-in-search-input"
            value={chat.inChatQuery}
            onChange={(e) => chat.setInChatQuery(e.target.value)}
            placeholder={t("chat.searchInChatPlaceholder")}
            autoFocus
          />
          {chat.inChatQuery && (
            <button
              type="button"
              className="icon-btn"
              onClick={() => chat.setInChatQuery("")}
              aria-label={t("common.clear")}
            >
              <Icon name="x" size={13} />
            </button>
          )}
        </div>
      )}

      {topics.length > 1 && (
        <div className="chat-topic-filter-bar">
          <button
            type="button"
            className={`chat-topic-chip${chat.topicFilter === null ? " is-active" : ""}`}
            onClick={() => chat.setTopicFilter(null)}
          >
            {t("chat.topicAll", { count: detail.messages.length })}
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
              <span className="truncate">{tp.subject}</span>
              <span className="chat-topic-chip-count">{tp.messageCount}</span>
            </button>
          ))}
        </div>
      )}
    </header>
  );
}
