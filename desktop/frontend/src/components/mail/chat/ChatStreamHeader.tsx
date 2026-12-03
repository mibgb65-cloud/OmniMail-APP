import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { ChatStreamHeaderActions } from "./ChatStreamHeaderActions";
import { ChatTopicSubbar } from "./ChatTopicSubbar";
import { resolvePeerProviders } from "./chatVisualHelpers";

export function ChatStreamHeader({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const chat = useChatView();
  const { conversation, topics } = detail;
  const isGroup = conversation.kind === "group";
  const allEmails = [
    conversation.primaryEmail,
    ...conversation.alternateEmails,
  ].filter(Boolean);
  const aliasTotal = allEmails.length;
  const providers = resolvePeerProviders(allEmails, workspace.accounts);
  const subtitleText = [
    conversation.subtitle,
    allEmails.slice(0, 2).join(" / "),
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <header className="chat-stream-header">
      <div className="chat-stream-header-top">
        <div className="chat-stream-identity">
          <div className="chat-stream-avatar-wrap">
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
              <>
                <div
                  className={`avatar avatar-tone-${conversation.avatarTone} chat-stream-avatar`}
                >
                  {conversation.avatarText}
                </div>
                <span className="chat-online-dot" aria-hidden="true" />
              </>
            )}
          </div>

          <div className="chat-stream-title-block">
            <div className="row" style={{ gap: 7, minWidth: 0 }}>
              <h2 className="chat-stream-title truncate">
                {conversation.displayName}
              </h2>
              {conversation.vip && (
                <span className="chat-vip-tag-pill">VIP</span>
              )}
              {isGroup ? (
                <span className="chat-header-merged-pill">
                  <Icon name="users" size={12} />
                  <span>
                    {t("chat.groupMembersBadge", {
                      count: conversation.participantCount,
                    })}
                  </span>
                </span>
              ) : (
                <span className="chat-header-merged-pill">
                  {providers.slice(0, 3).map((p) => (
                    <ProviderIcon key={p} provider={p} size={12} bare />
                  ))}
                  <span>
                    {aliasTotal > 1
                      ? t("chat.aliasMergedBadge", { count: aliasTotal })
                      : conversation.accountTags[0] ||
                        conversation.primaryEmail}
                  </span>
                </span>
              )}
            </div>
            <p className="chat-stream-subtitle truncate">{subtitleText}</p>
          </div>
        </div>

        <ChatStreamHeaderActions detail={detail} />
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

      <ChatTopicSubbar
        topics={topics}
        totalMessages={detail.totalMessageCount ?? detail.messages.length}
      />
    </header>
  );
}
