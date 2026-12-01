import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatPendingCard } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatAiPendingCard({ card }: { card: ChatPendingCard }) {
  const { t } = useI18n();
  const chat = useChatView();

  if (card.questions.length === 0) return null;

  return (
    <section
      className="chat-ai-pending-card"
      aria-label={t("chat.pendingCardTitle")}
    >
      <div className="chat-ai-pending-head">
        <div className="row" style={{ gap: 6, minWidth: 0 }}>
          <span className="chat-ai-pending-icon" aria-hidden="true">
            <Icon name="sparkle" size={14} />
          </span>
          <strong>{t("chat.pendingCardTitle")}</strong>
          <span className="chat-ai-pending-hint truncate">
            {t("chat.pendingHint")}
          </span>
        </div>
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
            <button
              key={q.id}
              type="button"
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
            </button>
          );
        })}
      </div>
    </section>
  );
}
