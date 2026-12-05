import { useState } from "react";
import Markdown from "react-markdown";
import { useI18n } from "../../i18n";
import type { AgentTurn } from "../../types/agent";
import { Icon } from "../common/Icon";
import { AgentToolTraceCard } from "./AgentToolTraceCard";
import { aiMarkdownOptions } from "./aiMarkdownOptions";

function ReasoningBlock({ text, running }: { text: string; running: boolean }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(running);
  return (
    <div className="agent-reasoning-box">
      <button
        type="button"
        className="agent-reasoning-toggle"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <span>
          {t(
            running
              ? "agentCopilot.reasoningRunning"
              : "agentCopilot.reasoningDone",
          )}
        </span>
        <Icon name={open ? "chevronUp" : "chevronDown"} size={12} />
      </button>
      {open && <div className="agent-reasoning-body">{text}</div>}
    </div>
  );
}

export function AgentTurnList({
  turns,
  onOpenDraft,
  onFocusApproval,
}: {
  turns: AgentTurn[];
  onOpenDraft: (draftId: string) => void;
  onFocusApproval: (approvalId: string) => void;
}) {
  const { t } = useI18n();

  if (!turns.length) {
    return (
      <div className="ai-card ai-card-tinted">
        <div className="ai-card-head">
          <span>{t("agentCopilot.emptySessionTitle")}</span>
        </div>
        <p className="ai-card-text">{t("agentCopilot.emptySessionDesc")}</p>
      </div>
    );
  }

  return (
    <div className="agent-turn-group">
      {turns.map((turn) => {
        if (turn.role === "user") {
          return (
            <div key={turn.id} className="ai-chat-bubble user">
              {turn.skillId && (
                <span className="agent-user-skill-tag">/{turn.skillId}</span>
              )}
              <span>{turn.content}</span>
            </div>
          );
        }

        const isRunning = turn.status === "running";
        return (
          <div key={turn.id} className="agent-turn-group">
            {turn.reasoningText && (
              <ReasoningBlock text={turn.reasoningText} running={isRunning} />
            )}
            <AgentToolTraceCard
              traces={turn.toolTraces}
              onOpenDraft={onOpenDraft}
              onFocusApproval={onFocusApproval}
            />
            {turn.content && (
              <div className="ai-chat-bubble assistant ai-markdown">
                <Markdown {...aiMarkdownOptions}>{turn.content}</Markdown>
              </div>
            )}
            {turn.status === "interrupted" && (
              <div className="text-xs text-muted">
                {t("agentCopilot.turnInterruptedTag")}
              </div>
            )}
            {turn.status === "failed" && (
              <div className="ai-status-box danger">
                {t("agentCopilot.turnFailedPrefix", {
                  message: turn.errorMessage || "unknown",
                })}
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
