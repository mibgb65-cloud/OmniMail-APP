import { ConversationAvatar } from "./ChatAvatar";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ChatStreamHeaderActions } from "./ChatStreamHeaderActions";

export function ChatStreamHeader({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const chat = useChatView();
  const { conversation } = detail;
  const isGroup = conversation.kind === "group";
  const allEmails = [
    conversation.primaryEmail,
    ...conversation.alternateEmails,
  ].filter(Boolean);
  const aliasTotal = allEmails.length;

  const memberNames =
    conversation.groupAvatars
      ?.slice(0, 3)
      .map((m) => m.name || m.email)
      .filter(Boolean) ?? [];
  const subtitleText = isGroup
    ? [
        t("chat.groupMembersBadge", { count: conversation.participantCount }),
        memberNames.join(t("chat.memberSeparator")),
      ]
        .filter(Boolean)
        .join(" · ")
    : [
        conversation.primaryEmail || conversation.subtitle,
        aliasTotal > 1 ? t("chat.aliasMergedBadge", { count: aliasTotal }) : "",
      ]
        .filter(Boolean)
        .join(" · ");

  return (
    <header className="chat-stream-header">
      <div className="chat-stream-header-top">
        <div className="chat-stream-identity">
          <div className="chat-stream-avatar-wrap">
            <ConversationAvatar
              item={conversation}
              className="chat-stream-avatar"
            />
          </div>
          <div className="chat-stream-title-block">
            <div className="row" style={{ gap: 7, minWidth: 0 }}>
              <h2
                className="chat-stream-title truncate"
                title={conversation.displayName}
              >
                {conversation.displayName}
              </h2>
              {conversation.vip && (
                <span className="chat-vip-tag-pill">VIP</span>
              )}
            </div>
            {subtitleText && (
              <p
                className="chat-stream-subtitle truncate"
                title={conversation.subtitle}
              >
                {subtitleText}
              </p>
            )}
          </div>
        </div>

        <ChatStreamHeaderActions detail={detail} />
      </div>

      {chat.inChatSearchOpen && (
        <div className="chat-in-search-row">
          <Icon name="search" size={13} />
          <Input
            variant="plain"
            type="text"
            className="chat-in-search-input"
            value={chat.inChatQuery}
            onChange={(e) => chat.setInChatQuery(e.target.value)}
            placeholder={t("chat.searchInChatPlaceholder")}
            autoFocus
          />
          {chat.inChatQuery && (
            <Button
              variant="icon"
              onClick={() => chat.setInChatQuery("")}
              aria-label={t("common.clear")}
            >
              <Icon name="x" size={13} />
            </Button>
          )}
        </div>
      )}
    </header>
  );
}
