import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { openOriginalMailFromChat } from "../../../state/openOriginalMailFromChat";
import { useAutoBubbleHtml } from "../../../state/useChatBubbleHtmlCache";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { ChatBubbleAttachments } from "./ChatBubbleAttachments";
import { ChatBubbleBodyContent } from "./ChatBubbleBodyContent";
import { ChatBubbleFooter } from "./ChatBubbleFooter";
import { MeetingInviteCard } from "../reader/MeetingInviteCard";
import { AiScheduleSuggestionCard } from "../../calendar/AiScheduleSuggestionCard";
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
  const hasHtml = Boolean(bubble.hasBodyHtml || bubble.bodyHtml);
  const modeOverride = chat.htmlModeOverride[bubble.id];
  const isRichMode =
    hasHtml &&
    (modeOverride ? modeOverride === "html" : Boolean(bubble.preferRichHtml));
  useAutoBubbleHtml({
    bubble,
    isRichMode,
    hasHtml,
    cacheScopeKey: chat.htmlCacheScopeKey ?? "",
    ensureBubbleHtml: chat.ensureBubbleHtml,
  });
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
    !isRichMode &&
    chat.stripQuotesEnabled &&
    bubble.hasTrimmedQuote &&
    (bubble.trimmedQuoteLines ?? 0) > 0;

  const openOriginalDetail = () => {
    void openOriginalMailFromChat({
      target: bubble,
      mailStore,
      setViewMode: chat.setViewMode,
      setScreen: workspace.setScreen,
      setCompactView: workspace.setCompactView,
    });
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
        className={`chat-bubble-row ${isOut ? "is-out" : "is-in"}${isRichMode ? " is-rich" : ""}${isAnchor ? " is-anchor" : ""}`}
      >
        {!isOut && (
          <div
            className={`avatar avatar-tone-${bubble.avatarTone} chat-bubble-avatar`}
            aria-hidden="true"
          >
            {bubble.avatarText}
          </div>
        )}

        <div
          className={`chat-bubble-card ${isOut ? "is-out" : "is-in"}${isRichMode ? " is-rich" : ""}`}
        >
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
                  {hasHtml && (
                    <button
                      type="button"
                      className={`chat-bubble-action-btn${isRichMode ? " is-active" : ""}`}
                      onClick={() => chat.toggleBubbleHtmlMode(bubble)}
                    >
                      {isRichMode
                        ? t("chat.togglePlainTextShort")
                        : t("chat.toggleRichHtmlShort")}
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

          <ChatBubbleBodyContent
            bubble={bubble}
            isRichMode={isRichMode}
            paragraphs={paragraphs}
          />

          <ChatBubbleAttachments bubble={bubble} />
          {bubble.meetingInvite ? (
            <MeetingInviteCard
              key={bubble.id}
              mailId={bubble.id}
              invite={bubble.meetingInvite}
            />
          ) : (
            !isOut &&
            !["spam", "trash", "drafts"].includes(bubble.folder) && (
              <AiScheduleSuggestionCard key={bubble.id} mailId={bubble.id} />
            )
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
