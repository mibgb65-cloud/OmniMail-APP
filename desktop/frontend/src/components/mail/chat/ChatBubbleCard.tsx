import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { SafeMailHtmlView } from "../reader/SafeMailHtmlView";
import { ChatBubbleAttachments } from "./ChatBubbleAttachments";

export function ChatBubbleCard({
  bubble,
  isGroup,
}: {
  bubble: ChatBubble;
  isGroup: boolean;
}) {
  const { t } = useI18n();
  const { workspace, mailStore } = useApp();
  const chat = useChatView();

  const isOut = bubble.direction === "out";
  const htmlExpanded = Boolean(chat.expandedHtmlIds[bubble.id]);
  const quoteExpanded = Boolean(chat.expandedQuoteIds[bubble.id]);
  const isAnchor = chat.replyAnchorMailId === bubble.id && !chat.newTopicMode;
  const paragraphs =
    chat.stripQuotesEnabled && !quoteExpanded
      ? bubble.cleanParagraphs
      : bubble.fullParagraphs;

  return (
    <div className="chat-bubble-block">
      {bubble.ccAddedNames && bubble.ccAddedNames.length > 0 && (
        <div className="chat-system-notice">
          <Icon name="users" size={12} />
          <span>
            {t("chat.ccAddedNotice", {
              names: bubble.ccAddedNames.join("、"),
            })}
          </span>
        </div>
      )}

      <article
        className={`chat-bubble-row ${isOut ? "is-out" : "is-in"}${isAnchor ? " is-anchor" : ""}`}
      >
        {!isOut && (
          <div
            className={`avatar avatar-tone-${bubble.avatarTone} chat-bubble-avatar`}
            aria-hidden="true"
          >
            {bubble.avatarText}
          </div>
        )}

        <div className={`chat-bubble-card ${isOut ? "is-out" : "is-in"}`}>
          <div className="chat-bubble-meta">
            {(!isOut || isGroup) && (
              <strong className="chat-bubble-sender">
                {bubble.senderName}
              </strong>
            )}
            {bubble.viaAliasEmail && (
              <span className="chat-via-alias-tag">
                {t("chat.viaAliasTag", { email: bubble.viaAliasEmail })}
              </span>
            )}
            {bubble.accountTag && (
              <span className="chat-conv-acc-tag">{bubble.accountTag}</span>
            )}
            {bubble.outboxState && (
              <span className="chat-outbox-badge">
                {bubble.outboxState === "scheduled"
                  ? t("chat.outboxScheduled")
                  : t("chat.outboxSending")}
              </span>
            )}
            <span className="chat-bubble-time" title={bubble.fullTimeText}>
              {bubble.timeText}
            </span>
            {isOut && (
              <span className="chat-bubble-read-check" aria-hidden="true">
                <Icon name="checkCheck" size={13} />
              </span>
            )}
          </div>

          <div className="chat-bubble-body">
            {paragraphs.map((p, idx) => (
              <p key={`${bubble.id}-p-${idx}`}>{p}</p>
            ))}
          </div>

          {chat.stripQuotesEnabled &&
            bubble.hasTrimmedQuote &&
            (bubble.trimmedQuoteLines ?? 0) > 0 && (
              <button
                type="button"
                className="chat-quote-fold-chip"
                onClick={() => chat.toggleExpandedQuote(bubble.id)}
              >
                <span>
                  {t("chat.trimmedQuotesHint", {
                    count: bubble.trimmedQuoteLines ?? 1,
                  })}
                </span>
                <strong>
                  {quoteExpanded
                    ? t("chat.hideTrimmedQuotes")
                    : t("chat.showTrimmedQuotes")}
                </strong>
              </button>
            )}

          <ChatBubbleAttachments bubble={bubble} />

          {htmlExpanded && bubble.bodyHtml && (
            <div className="chat-bubble-html-frame">
              <SafeMailHtmlView
                html={bubble.bodyHtml}
                theme={workspace.settings.theme}
                htmlThemeMode={workspace.settings.darkHtmlMode ?? "adaptive"}
              />
            </div>
          )}

          <div className="chat-bubble-actions">
            <button
              type="button"
              className="chat-bubble-action-btn"
              onClick={() => chat.quoteReplyBubble(bubble)}
            >
              <Icon name="reply" size={12} />
              <span>{t("chat.actionQuoteReply")}</span>
            </button>
            {bubble.bodyHtml && (
              <button
                type="button"
                className={`chat-bubble-action-btn${htmlExpanded ? " is-active" : ""}`}
                onClick={() => chat.toggleExpandedHtml(bubble.id)}
              >
                <Icon name="code" size={12} />
                <span>
                  {htmlExpanded
                    ? t("chat.collapseOriginalHtml")
                    : t("chat.expandOriginalHtml")}
                </span>
              </button>
            )}
            <button
              type="button"
              className="chat-bubble-action-btn"
              onClick={() => {
                mailStore.openMail(bubble.id);
                chat.setViewMode("list");
              }}
            >
              <Icon name="external" size={12} />
              <span>{t("chat.actionViewDetail")}</span>
            </button>
          </div>
        </div>
      </article>
    </div>
  );
}
