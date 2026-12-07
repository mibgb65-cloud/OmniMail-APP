import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { ChatBubble } from "../../../types/chat";
import {
  requestMailScheduleExtraction,
  useMailScheduleExtractEntry,
} from "../../calendar/calendarExtractBus";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function ChatBubbleHoverBar({
  bubble,
  isOut,
  hasHtml,
  isRichMode,
  hasFoldedQuote,
  quoteExpanded,
  onOpenOriginal,
}: {
  bubble: ChatBubble;
  isOut: boolean;
  hasHtml: boolean;
  isRichMode: boolean;
  hasFoldedQuote: boolean;
  quoteExpanded: boolean;
  onOpenOriginal: () => void;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const chat = useChatView();
  const trState = chat.bubbleTranslations[bubble.id];
  const trActive = Boolean(trState?.visible);
  const extractEntry = useMailScheduleExtractEntry(bubble.id);
  const canExtractSchedule =
    !isOut &&
    !bubble.meetingInvite &&
    Boolean(workspace.settings?.aiEnabled) &&
    isWailsDesktop() &&
    !["spam", "trash", "drafts"].includes(bubble.folder) &&
    bubble.securityWarning?.level !== "danger" &&
    !(bubble.attachments ?? []).some((a) => a.ext.toLowerCase() === "ics");

  return (
    <div className="chat-bubble-hover-bar">
      <Tooltip label={t("chat.actionQuoteReply")}>
        <button
          type="button"
          className="chat-hover-icon-btn"
          aria-label={t("chat.actionQuoteReply")}
          onClick={() => chat.quoteReplyBubble(bubble)}
        >
          <Icon name="reply" size={12} />
        </button>
      </Tooltip>

      {!isOut && (
        <Tooltip label={t("chat.actionTranslateShort")}>
          <button
            type="button"
            className={`chat-hover-icon-btn${trActive ? " is-active" : ""}`}
            aria-label={t("chat.actionTranslateShort")}
            onClick={() => chat.toggleBubbleTranslation(bubble)}
          >
            <Icon name="language" size={12} />
            <span className="chat-sr-only">
              {trState?.phase === "pending"
                ? t("chat.translatingShort")
                : t("chat.actionTranslateShort")}
            </span>
          </button>
        </Tooltip>
      )}

      {hasFoldedQuote && (
        <Tooltip
          label={
            quoteExpanded
              ? t("chat.hideTrimmedQuotes")
              : t("chat.showTrimmedQuotes")
          }
        >
          <button
            type="button"
            className={`chat-hover-icon-btn${quoteExpanded ? " is-active" : ""}`}
            aria-label={
              quoteExpanded
                ? t("chat.hideTrimmedQuotes")
                : t("chat.showTrimmedQuotes")
            }
            onClick={() => chat.toggleExpandedQuote(bubble.id)}
          >
            <Icon name="chevronDown" size={12} />
          </button>
        </Tooltip>
      )}

      {hasHtml && (
        <Tooltip
          label={
            isRichMode
              ? t("chat.togglePlainTextShort")
              : t("chat.expandOriginalHtml")
          }
        >
          <button
            type="button"
            className={`chat-hover-icon-btn${isRichMode ? " is-active" : ""}`}
            aria-label={
              isRichMode
                ? t("chat.togglePlainTextShort")
                : t("chat.toggleRichHtmlShort")
            }
            onClick={() => chat.toggleBubbleHtmlMode(bubble)}
          >
            <Icon name="code" size={12} />
            <span className="chat-sr-only">
              {isRichMode
                ? t("chat.togglePlainTextShort")
                : t("chat.toggleRichHtmlShort")}
            </span>
          </button>
        </Tooltip>
      )}

      {canExtractSchedule && (
        <Tooltip label={t("calendar.extract")}>
          <button
            type="button"
            className={`chat-hover-icon-btn${extractEntry.active ? " is-active" : ""}`}
            aria-label={t("calendar.extract")}
            disabled={extractEntry.busy}
            onClick={() => requestMailScheduleExtraction(bubble.id)}
          >
            <Icon name="calendar" size={12} />
          </button>
        </Tooltip>
      )}

      <Tooltip label={t("chat.viewFullOriginalMail")}>
        <button
          type="button"
          className="chat-hover-icon-btn"
          aria-label={t("chat.viewFullOriginalMail")}
          onClick={onOpenOriginal}
        >
          <Icon name="external" size={12} />
        </button>
      </Tooltip>
    </div>
  );
}
