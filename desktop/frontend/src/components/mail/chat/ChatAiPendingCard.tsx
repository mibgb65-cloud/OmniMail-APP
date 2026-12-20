import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatPendingCard } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatAiPendingCard({ card }: { card: ChatPendingCard }) {
  const { t } = useI18n();
  const chat = useChatView();

  if (card.questions.length === 0) return null;
  const titleText = t("chat.pendingCardTitle", {
    count: card.questions.length,
  });

  const handleFillAll = () => {
    card.questions.forEach((q, idx) => {
      if (!chat.checkedQuestionIds[q.id]) {
        chat.togglePendingQuestion(q, idx);
      }
    });
  };

  return (
    <section className="chat-ai-pending-card" aria-label={titleText}>
      <span className="chat-ai-pending-icon" aria-hidden="true">
        <Icon name="omniAi" size={16} />
      </span>

      <div className="chat-ai-pending-body">
        <div className="chat-ai-pending-head">
          <strong>{titleText}</strong>
          {card.deadlineText && (
            <span className="chat-ai-deadline-pill">
              {t("chat.pendingDeadlineBadge", { deadline: card.deadlineText })}
            </span>
          )}
        </div>

        <div className="chat-ai-question-list">
          {card.questions.map((q, idx) => {
            const checked = Boolean(chat.checkedQuestionIds[q.id]);
            return (
              <Button
                variant="plain"
                key={q.id}
                role="checkbox"
                aria-checked={checked}
                className={`chat-ai-question-item${checked ? " is-checked" : ""}`}
                onClick={() => chat.togglePendingQuestion(q, idx)}
              >
                <span className="chat-ai-check-box" aria-hidden="true">
                  {checked && <Icon name="check" size={11} />}
                </span>
                <span className="chat-ai-question-text">
                  {idx + 1}. {q.text}
                </span>
              </Button>
            );
          })}
        </div>
      </div>

      <Button
        variant="plain"
        className="chat-ai-fill-btn"
        onClick={handleFillAll}
      >
        {t("chat.fillDraftBtn")}
      </Button>
    </section>
  );
}
