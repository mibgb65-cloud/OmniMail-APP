import { useI18n } from "../../../i18n";
import type { ChatConversationItem } from "../../../types/chat";
import { Icon } from "../../common/Icon";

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
  const isGroup = item.kind === "group";
  const aliasTotal = 1 + item.alternateEmails.length;

  return (
    <button
      type="button"
      className={`chat-conv-row${selected ? " is-selected" : ""}${item.unreadCount > 0 ? " is-unread" : ""}`}
      onClick={onSelect}
      aria-current={selected ? "true" : undefined}
    >
      <div className="chat-conv-avatar-wrap">
        {isGroup && item.groupAvatars && item.groupAvatars.length > 1 ? (
          <div className="chat-group-avatar-grid" aria-hidden="true">
            {item.groupAvatars.slice(0, 4).map((m) => (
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
            className={`avatar avatar-tone-${item.avatarTone} chat-conv-avatar`}
          >
            {item.avatarText}
          </div>
        )}
        {item.vip && (
          <span className="chat-conv-vip-badge" aria-hidden="true">
            ★
          </span>
        )}
      </div>

      <div className="chat-conv-main">
        <div className="chat-conv-top">
          <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
            <span className="chat-conv-name truncate">{item.displayName}</span>
            {!isGroup && aliasTotal > 1 && (
              <span className="chat-conv-alias-pill">
                {t("chat.aliasMergedBadge", { count: aliasTotal })}
              </span>
            )}
            {isGroup && (
              <span className="chat-conv-alias-pill">
                {item.participantCount}P
              </span>
            )}
          </div>
          <span className="chat-conv-time">{item.timeText}</span>
        </div>

        <div className="chat-conv-bottom">
          <div className="chat-conv-snippet-wrap">
            {item.latestDirection === "out" && (
              <span className="chat-conv-out-check" aria-hidden="true">
                <Icon name="checkCheck" size={13} />
              </span>
            )}
            <span className="chat-conv-snippet truncate">
              {item.snippet || item.latestSubject}
            </span>
          </div>

          <div className="chat-conv-badges">
            {item.hasAttachment && (
              <span className="chat-conv-att-icon" aria-hidden="true">
                <Icon name="paperclip" size={12} />
              </span>
            )}
            {item.accountTags[0] && (
              <span className="chat-conv-acc-tag">{item.accountTags[0]}</span>
            )}
            {item.unreadCount > 0 && (
              <span className="chat-conv-unread-pill">
                {item.unreadCount > 99 ? "99+" : item.unreadCount}
              </span>
            )}
          </div>
        </div>
      </div>
    </button>
  );
}
