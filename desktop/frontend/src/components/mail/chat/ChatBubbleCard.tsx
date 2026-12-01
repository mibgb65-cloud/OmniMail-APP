import { Fragment } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { SafeMailHtmlView } from "../reader/SafeMailHtmlView";
import { ChatBubbleAttachments } from "./ChatBubbleAttachments";
import { ChatBubbleFooter } from "./ChatBubbleFooter";
import { inferProviderFromEmail } from "./chatVisualHelpers";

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

  const trState = chat.bubbleTranslations[bubble.id];
  const trActive = Boolean(trState?.visible);

  const senderProvider = inferProviderFromEmail(
    bubble.viaAliasEmail || bubble.senderEmail,
    workspace.accounts,
  );
  const outAcc =
    workspace.accounts.find((a) => a.id === bubble.accountId) ??
    workspace.accounts[0];
  const hasFoldedQuote =
    chat.stripQuotesEnabled &&
    bubble.hasTrimmedQuote &&
    (bubble.trimmedQuoteLines ?? 0) > 0;

  const openOriginalDetail = () => {
    mailStore.openMail(bubble.id);
    chat.setViewMode("list");
  };

  return (
    <div className="chat-bubble-block">
      {bubble.ccAddedNames && bubble.ccAddedNames.length > 0 && (
        <div className="chat-system-notice">
          <Icon name="users" size={12} />
          <span>
            {t("chat.ccAddedNotice", { names: bubble.ccAddedNames.join("、") })}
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
          {(!isOut || isGroup) && (
            <div className="chat-bubble-meta">
              <div className="chat-bubble-meta-left">
                <strong className="chat-bubble-sender">
                  {bubble.senderName}
                </strong>
                <span
                  className={`chat-sender-email-pill truncate${bubble.viaAliasEmail ? " is-alias" : ""}`}
                >
                  <ProviderIcon provider={senderProvider} size={11} bare />
                  <span className="truncate">
                    {bubble.viaAliasEmail
                      ? t("chat.viaAliasTag", { email: bubble.viaAliasEmail })
                      : bubble.senderEmail}
                  </span>
                </span>
              </div>

              <div className="chat-bubble-meta-right">
                <div className="chat-bubble-inline-actions">
                  <button
                    type="button"
                    className="chat-bubble-action-btn"
                    onClick={() => chat.quoteReplyBubble(bubble)}
                  >
                    {t("chat.actionQuoteShort")}
                  </button>
                  {!isOut && (
                    <button
                      type="button"
                      className={`chat-bubble-action-btn${trActive ? " is-active" : ""}`}
                      onClick={() => chat.toggleBubbleTranslation(bubble)}
                    >
                      {trState?.phase === "pending"
                        ? t("chat.translatingShort")
                        : t("chat.actionTranslateShort")}
                    </button>
                  )}
                  {bubble.bodyHtml && (
                    <button
                      type="button"
                      className={`chat-bubble-action-btn${htmlExpanded ? " is-active" : ""}`}
                      onClick={() => chat.toggleExpandedHtml(bubble.id)}
                    >
                      {t("chat.actionHtmlShort")}
                    </button>
                  )}
                  <button
                    type="button"
                    className="chat-bubble-action-btn"
                    onClick={openOriginalDetail}
                  >
                    {t("chat.actionDetailShort")}
                  </button>
                </div>
                <span className="chat-bubble-time" title={bubble.fullTimeText}>
                  {bubble.timeText}
                </span>
              </div>
            </div>
          )}

          <div className="chat-bubble-body">
            {paragraphs.map((p, idx) => {
              const translated = trActive
                ? trState?.segments[p.trim()]
                : undefined;
              return (
                <Fragment key={`${bubble.id}-p-${idx}`}>
                  <p>{p}</p>
                  {translated && translated !== p.trim() && (
                    <p className="chat-bubble-bilingual-line">{translated}</p>
                  )}
                </Fragment>
              );
            })}
          </div>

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

          <ChatBubbleFooter
            bubble={bubble}
            isOut={isOut}
            outAccount={outAcc}
            hasFoldedQuote={Boolean(hasFoldedQuote)}
            quoteExpanded={quoteExpanded}
            onToggleQuote={() => chat.toggleExpandedQuote(bubble.id)}
            onQuoteReply={() => chat.quoteReplyBubble(bubble)}
            onOpenDetail={openOriginalDetail}
          />
        </div>
      </article>
    </div>
  );
}
