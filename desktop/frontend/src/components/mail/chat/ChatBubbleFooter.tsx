import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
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
  const chat = useChatView();
  const [nowMs, setNowMs] = useState(() => Date.now());

  const state = bubble.outboxState;
  const isUndoPending = state === "undo_pending";
  const isScheduled = state === "scheduled";
  const isFailed =
    state === "failed" ||
    state === "failed_retry" ||
    Boolean(bubble.outboxError);

  useEffect(() => {
    if (!isUndoPending || !bubble.outboxNotBeforeMs) return;
    const timer = window.setInterval(() => setNowMs(Date.now()), 500);
    return () => window.clearInterval(timer);
  }, [bubble.outboxNotBeforeMs, isUndoPending]);

  if (isOut) {
    const remainSec = bubble.outboxNotBeforeMs
      ? Math.max(0, Math.ceil((bubble.outboxNotBeforeMs - nowMs) / 1000))
      : 0;
    const undoActive =
      isUndoPending && (!bubble.outboxNotBeforeMs || remainSec > 0);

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
          {undoActive && (
            <button
              type="button"
              className="chat-outbox-action-btn"
              onClick={() => void chat.recallBubble(bubble)}
            >
              <Icon name="reply" size={10} />
              <span>
                {remainSec > 0
                  ? t("chat.recallCountdownBtn", { sec: remainSec })
                  : t("chat.recallBtn")}
              </span>
            </button>
          )}

          {isScheduled && (
            <>
              <button
                type="button"
                className="chat-outbox-action-btn"
                onClick={() => void chat.sendScheduledNow(bubble)}
              >
                {t("chat.sendNowBtn")}
              </button>
              <button
                type="button"
                className="chat-outbox-action-btn"
                onClick={() => void chat.recallBubble(bubble)}
              >
                {t("chat.recallBtn")}
              </button>
            </>
          )}

          {isFailed && (
            <>
              <button
                type="button"
                className="chat-outbox-action-btn is-danger"
                title={bubble.outboxError}
                onClick={() => void chat.retryBubble(bubble)}
              >
                <Icon name="refresh" size={10} />
                <span>{t("chat.retrySendBtn")}</span>
              </button>
              <button
                type="button"
                className="chat-outbox-action-btn"
                onClick={() => void chat.recallBubble(bubble)}
              >
                {t("chat.recallBtn")}
              </button>
            </>
          )}

          {!state && !isFailed && (
            <button
              type="button"
              className="chat-bubble-action-btn"
              onClick={onQuoteReply}
            >
              {t("chat.actionQuoteShort")}
            </button>
          )}

          <span className="chat-bubble-time" title={bubble.fullTimeText}>
            {bubble.timeText}
          </span>

          {isFailed ? (
            <span
              className="chat-outbox-badge is-failed"
              title={bubble.outboxError}
            >
              {t("chat.outboxFailed")}
            </span>
          ) : isScheduled ? (
            <span className="chat-outbox-badge">
              {t("chat.outboxScheduled")}
            </span>
          ) : state && undoActive ? (
            <span className="chat-outbox-badge">{t("chat.outboxSending")}</span>
          ) : (
            <span className="chat-out-delivered">
              {t("chat.deliveredStatus")}
            </span>
          )}
        </div>
      </div>
    );
  }

  const hasHtml = Boolean(bubble.hasBodyHtml || bubble.bodyHtml);
  if (!hasFoldedQuote && !hasHtml) return null;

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
