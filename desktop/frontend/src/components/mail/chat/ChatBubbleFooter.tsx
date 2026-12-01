import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { formatAccountSendLabel } from "./chatVisualHelpers";

export function ChatBubbleFooter({
  bubble,
  isOut,
  outAccount,
  hasFoldedQuote,
  quoteExpanded,
  onToggleQuote,
  onQuoteReply,
  onOpenDetail,
}: {
  bubble: ChatBubble;
  isOut: boolean;
  outAccount?: EmailAccount;
  hasFoldedQuote: boolean;
  quoteExpanded: boolean;
  onToggleQuote: () => void;
  onQuoteReply: () => void;
  onOpenDetail: () => void;
}) {
  const { t } = useI18n();

  if (isOut) {
    return (
      <div className="chat-bubble-out-footer">
        <span className="chat-out-via-pill">
          <ProviderIcon
            provider={outAccount?.provider ?? "imap"}
            size={12}
            bare
          />
          <span>
            {t("chat.sentViaAccount", {
              account: formatAccountSendLabel(outAccount),
            })}
          </span>
        </span>
        <div className="chat-bubble-meta-right">
          <button
            type="button"
            className="chat-bubble-action-btn"
            onClick={onQuoteReply}
          >
            {t("chat.actionQuoteShort")}
          </button>
          <span className="chat-bubble-time" title={bubble.fullTimeText}>
            {bubble.timeText}
          </span>
          {bubble.outboxState ? (
            <span className="chat-outbox-badge">
              {bubble.outboxState === "scheduled"
                ? t("chat.outboxScheduled")
                : t("chat.outboxSending")}
            </span>
          ) : (
            <span className="chat-out-delivered">
              {t("chat.deliveredStatus")}
            </span>
          )}
        </div>
      </div>
    );
  }

  if (!hasFoldedQuote && !bubble.bodyHtml) return null;

  return (
    <div className="chat-bubble-in-footer">
      {hasFoldedQuote ? (
        <button
          type="button"
          className="chat-quote-fold-chip"
          onClick={onToggleQuote}
        >
          <span>
            {t("chat.trimmedQuotesHint", {
              count: bubble.trimmedQuoteLines ?? 1,
            })}{" "}
            ·{" "}
          </span>
          <strong>
            {quoteExpanded
              ? t("chat.hideTrimmedQuotes")
              : t("chat.showTrimmedQuotes")}
          </strong>
        </button>
      ) : (
        <span />
      )}
      <button
        type="button"
        className="chat-view-full-link"
        onClick={onOpenDetail}
      >
        <Icon name="external" size={11} />
        <span>{t("chat.viewFullOriginalMail")}</span>
      </button>
    </div>
  );
}
