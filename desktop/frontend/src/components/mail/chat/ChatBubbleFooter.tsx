import { Button } from "../../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatBubbleFooter({
  bubble,
  isOut,
}: {
  bubble: ChatBubble;
  isOut: boolean;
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

  if (!isOut) return null;

  const remainSec = bubble.outboxNotBeforeMs
    ? Math.max(0, Math.ceil((bubble.outboxNotBeforeMs - nowMs) / 1000))
    : 0;
  const undoActive =
    isUndoPending && (!bubble.outboxNotBeforeMs || remainSec > 0);
  const hasTransientState = Boolean(
    undoActive || isScheduled || isFailed || state,
  );

  if (!hasTransientState) return null;

  return (
    <div className="chat-bubble-out-transient">
      {undoActive && (
        <Button
          variant="plain"
          className="chat-outbox-action-btn"
          onClick={() => void chat.recallBubble(bubble)}
        >
          <Icon name="reply" size={10} />
          <span>
            {remainSec > 0
              ? t("chat.recallCountdownBtn", { sec: remainSec })
              : t("chat.recallBtn")}
          </span>
        </Button>
      )}

      {isScheduled && (
        <>
          <Button
            variant="plain"
            className="chat-outbox-action-btn"
            onClick={() => void chat.sendScheduledNow(bubble)}
          >
            {t("chat.sendNowBtn")}
          </Button>
          <Button
            variant="plain"
            className="chat-outbox-action-btn"
            onClick={() => void chat.recallBubble(bubble)}
          >
            {t("chat.recallBtn")}
          </Button>
        </>
      )}

      {isFailed && (
        <>
          <Button
            variant="plain"
            className="chat-outbox-action-btn is-danger"
            title={bubble.outboxError}
            onClick={() => void chat.retryBubble(bubble)}
          >
            <Icon name="refresh" size={10} />
            <span>{t("chat.retrySendBtn")}</span>
          </Button>
          <Button
            variant="plain"
            className="chat-outbox-action-btn"
            onClick={() => void chat.recallBubble(bubble)}
          >
            {t("chat.recallBtn")}
          </Button>
        </>
      )}

      {isFailed ? (
        <span
          className="chat-outbox-badge is-failed"
          title={bubble.outboxError}
        >
          {t("chat.outboxFailed")}
        </span>
      ) : isScheduled ? (
        <span className="chat-outbox-badge">{t("chat.outboxScheduled")}</span>
      ) : (
        state &&
        undoActive && (
          <span className="chat-outbox-badge">{t("chat.outboxSending")}</span>
        )
      )}
    </div>
  );
}
