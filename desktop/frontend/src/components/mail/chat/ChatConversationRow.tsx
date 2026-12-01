import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { ChatConversationItem } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { resolvePeerProviders } from "./chatVisualHelpers";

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
  const { workspace } = useApp();
  const isGroup = item.kind === "group";
  const allEmails = [item.primaryEmail, ...item.alternateEmails];
  const aliasTotal = allEmails.length;
  const providers = resolvePeerProviders(allEmails, workspace.accounts);

  const rawSnippet = item.snippet || item.latestSubject;
  const snippetText =
    item.latestDirection === "out" && !/^(你[:：]|You:)/i.test(rawSnippet)
      ? `${t("chat.youPrefix")}${rawSnippet}`
      : rawSnippet;
  const cleanTopic = item.latestSubject
    .replace(/^(Re|Fwd|Fw|回复|转发)[:：]\s*/gi, "")
    .trim();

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
        {!isGroup &&
          (aliasTotal > 1 ? (
            <span className="chat-online-dot" aria-hidden="true" />
          ) : (
            <span className="chat-conv-provider-badge" aria-hidden="true">
              <ProviderIcon provider={providers[0]} size={10} bare />
            </span>
          ))}
      </div>

      <div className="chat-conv-main">
        <div className="chat-conv-top">
          <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
            <span className="chat-conv-name truncate">{item.displayName}</span>
            {!isGroup && aliasTotal > 1 && (
              <span
                className="chat-provider-stack-pill"
                title={t("chat.aliasMergedBadge", { count: aliasTotal })}
              >
                {providers.slice(0, 3).map((p) => (
                  <ProviderIcon key={p} provider={p} size={11} bare />
                ))}
                <span>{aliasTotal}</span>
              </span>
            )}
            {isGroup && (
              <span className="chat-conv-group-pill">
                {t("chat.groupShortBadge", { count: item.participantCount })}
              </span>
            )}
          </div>
          <span className="chat-conv-time">{item.timeText}</span>
        </div>

        <div className="chat-conv-snippet truncate">{snippetText}</div>

        <div className="chat-conv-bottom">
          <div className="chat-conv-foot-tags">
            {cleanTopic && (
              <span className="chat-conv-topic-tag truncate">
                # {cleanTopic}
              </span>
            )}
            {item.hasAttachment && (
              <span className="chat-conv-topic-tag">
                <Icon name="paperclip" size={10} />{" "}
                {t("chat.attachmentShortTag")}
              </span>
            )}
          </div>

          <div className="chat-conv-badges">
            {item.unreadCount > 0 ? (
              <span className="chat-conv-unread-pill">
                {item.unreadCount > 99 ? "99+" : item.unreadCount}
              </span>
            ) : (
              item.latestDirection === "out" && (
                <span className="chat-conv-delivered">
                  {t("chat.deliveredStatus")}
                </span>
              )
            )}
          </div>
        </div>
      </div>
    </button>
  );
}
