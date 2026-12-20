import { SenderAvatar } from "../SenderAvatar";
import { identityTone } from "../senderIdentity";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { openOriginalMailFromChat } from "../../../state/openOriginalMailFromChat";
import { useAutoBubbleHtml } from "../../../state/useChatBubbleHtmlCache";
import type { ChatBubble } from "../../../types/chat";
import { AiScheduleSuggestionCard } from "../../calendar/AiScheduleSuggestionCard";
import { Icon } from "../../common/Icon";
import { MeetingInviteCard } from "../reader/MeetingInviteCard";
import "../../calendar/calendar.css";
import "../../calendar/calendar-components.css";
import "../../calendar/calendar-cards.css";
import "../../calendar/calendar-form.css";
import "../../calendar/calendar-ai-extract.css";
import { ChatBubbleAttachments } from "./ChatBubbleAttachments";
import { ChatBubbleBodyContent } from "./ChatBubbleBodyContent";
import { ChatBubbleFooter } from "./ChatBubbleFooter";
import { ChatBubbleHoverBar } from "./ChatBubbleHoverBar";

export function ChatBubbleCard({
  bubble,
  isGroup,
  showTopicLead = false,
}: {
  bubble: ChatBubble;
  isGroup: boolean;
  showTopicLead?: boolean;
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
      : bubble.fullParagraphs?.length
        ? bubble.fullParagraphs
        : bubble.cleanParagraphs;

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
          <SenderAvatar
            className="chat-bubble-avatar"
            name={bubble.senderName}
            email={bubble.senderEmail}
            avatarText={bubble.avatarText}
            avatarTone={bubble.avatarTone}
          />
        )}
        <div className={`chat-bubble-stack ${isOut ? "is-out" : "is-in"}`}>
          <div className={`chat-bubble-line ${isOut ? "is-out" : "is-in"}`}>
            <div
              tabIndex={-1}
              className={`chat-bubble-card ${isOut ? "is-out" : "is-in"}${isRichMode ? " is-rich" : ""}`}
            >
              <div className="chat-message-meta">
                {(isGroup || isOut) && (
                  <strong
                    className="chat-bubble-group-sender truncate"
                    data-tone={
                      isOut
                        ? "blue"
                        : identityTone(
                            bubble.senderEmail,
                            bubble.avatarTone,
                            bubble.senderName,
                          )
                    }
                    title={isOut ? undefined : bubble.senderEmail}
                  >
                    {isOut
                      ? t("chat.fromMe")
                      : bubble.senderName || bubble.senderEmail}
                  </strong>
                )}
                <span
                  className="chat-bubble-time-ext"
                  title={bubble.fullTimeText}
                >
                  {bubble.timeText}
                </span>
              </div>
              {showTopicLead &&
                bubble.normalizedTopic &&
                (!isGroup ||
                  bubble.normalizedTopic.trim() !==
                    chat.detail?.conversation.displayName.trim()) && (
                  <div className="chat-bubble-topic-lead">
                    <Icon name="mail" size={12} />
                    <span className="truncate" title={bubble.normalizedTopic}>
                      {bubble.normalizedTopic}
                    </span>
                  </div>
                )}
              {bubble.securityWarning && (
                <div
                  className={`chat-bubble-sec-banner is-${bubble.securityWarning.level}`}
                  role="alert"
                >
                  <Icon name="shieldWarning" size={14} />
                  <div>
                    <strong>{bubble.securityWarning.title}</strong>
                    <p>{bubble.securityWarning.detail}</p>
                  </div>
                </div>
              )}

              <ChatBubbleBodyContent
                bubble={bubble}
                isRichMode={isRichMode}
                paragraphs={paragraphs}
                onOpenOriginal={openOriginalDetail}
              />
            </div>

            <ChatBubbleHoverBar
              bubble={bubble}
              isOut={isOut}
              hasHtml={hasHtml}
              isRichMode={isRichMode}
              hasFoldedQuote={Boolean(hasFoldedQuote)}
              quoteExpanded={quoteExpanded}
              onOpenOriginal={openOriginalDetail}
            />
          </div>

          <ChatBubbleAttachments bubble={bubble} />

          {bubble.meetingInvite ? (
            <MeetingInviteCard
              key={bubble.id}
              mailId={bubble.id}
              invite={bubble.meetingInvite}
            />
          ) : (
            !isOut &&
            !["spam", "trash", "drafts"].includes(bubble.folder) &&
            bubble.securityWarning?.level !== "danger" && (
              <AiScheduleSuggestionCard
                key={bubble.id}
                mailId={bubble.id}
                accountId={bubble.accountId}
                showIdleTrigger={false}
              />
            )
          )}

          <ChatBubbleFooter bubble={bubble} isOut={isOut} />
        </div>
      </article>
    </div>
  );
}
