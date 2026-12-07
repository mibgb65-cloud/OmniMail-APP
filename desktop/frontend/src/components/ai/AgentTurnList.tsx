import { useState } from "react";
import Markdown from "react-markdown";
import { useI18n } from "../../i18n";
import type {
  AgentPermissionDecision,
  AgentToolPermissionRequest,
  AgentTurn,
} from "../../types/agent";
import { Icon } from "../common/Icon";
import { AgentCollapseChevron, AgentCollapsePanel } from "./AgentCollapsePanel";
import { AgentEmptyWelcome } from "./AgentEmptyWelcome";
import { AgentPermissionCard } from "./AgentPermissionCard";
import {
  AgentThinkingIndicator,
  AgentThinkingWave,
  useElapsedSeconds,
} from "./AgentThinkingIndicator";
import { AgentToolTraceCard } from "./AgentToolTraceCard";
import { aiMarkdownOptions } from "./aiMarkdownOptions";

function ReasoningBlock({
  text,
  running,
  showCaret,
  startedAt,
}: {
  text: string;
  running: boolean;
  showCaret: boolean;
  startedAt?: number;
}) {
  const { t } = useI18n();
  const [userOpen, setUserOpen] = useState<boolean | null>(null);
  const open = userOpen ?? running;
  const elapsed = useElapsedSeconds(running, startedAt);
  const titleKey = running
    ? "agentCopilot.reasoningRunning"
    : "agentCopilot.reasoningDone";

  return (
    <div
      className="agent-reasoning-box"
      data-running={running ? "true" : "false"}
      data-open={open ? "true" : "false"}
    >
      <button
        type="button"
        className="agent-reasoning-toggle"
        aria-expanded={open}
        onClick={() => setUserOpen(!open)}
      >
        <span className="row" style={{ gap: 6, minWidth: 0 }}>
          <Icon name="sparkle" size={12} />
          <span className="truncate">{t(titleKey)}</span>
          {running && <span className="agent-thinking-elapsed">{elapsed}</span>}
        </span>
        <span className="row" style={{ gap: 6, flexShrink: 0 }}>
          {running && <AgentThinkingWave />}
          <AgentCollapseChevron open={open} />
        </span>
      </button>
      <AgentCollapsePanel open={open}>
        <div className="agent-reasoning-body">
          {text}
          {showCaret && (
            <span className="agent-stream-caret" aria-hidden="true" />
          )}
        </div>
      </AgentCollapsePanel>
    </div>
  );
}

function stripLeadingSkillSlash(content: string, skillId?: string): string {
  if (!skillId) return content;
  const prefix = `/${skillId}`;
  const trimmed = content.trimStart();
  if (trimmed.toLowerCase().startsWith(prefix.toLowerCase())) {
    const rest = trimmed.slice(prefix.length).trimStart();
    return rest || content;
  }
  return content;
}

export function AgentTurnList({
  turns,
  pendingPermissions = [],
  onResolvePermission,
  onOpenDraft,
  onFocusApproval,
  onQuickPrompt,
}: {
  turns: AgentTurn[];
  pendingPermissions?: AgentToolPermissionRequest[];
  onResolvePermission?: (
    requestId: string,
    decision: AgentPermissionDecision,
  ) => void;
  onOpenDraft: (draftId: string) => void;
  onFocusApproval: (approvalId: string) => void;
  onQuickPrompt?: (prompt: string, skillId?: string) => void;
}) {
  const { t } = useI18n();

  if (!turns.length) {
    return <AgentEmptyWelcome onQuickPrompt={onQuickPrompt} />;
  }

  let latestRunningId = "";
  for (let i = turns.length - 1; i >= 0; i -= 1) {
    if (turns[i].role === "assistant" && turns[i].status === "running") {
      latestRunningId = turns[i].id;
      break;
    }
  }

  return (
    <div className="agent-turn-group">
      {turns.map((turn) => {
        if (turn.role === "user") {
          const cleanBody = stripLeadingSkillSlash(turn.content, turn.skillId);
          return (
            <div
              key={turn.id}
              className="ai-chat-bubble user agent-user-bubble"
            >
              {turn.skillId && (
                <span className="agent-user-skill-tag">/{turn.skillId}</span>
              )}
              <span>{cleanBody}</span>
            </div>
          );
        }

        const isRunning = turn.id === latestRunningId;
        const turnPerms = pendingPermissions.filter(
          (p) => p.turnId === turn.id,
        );
        const hasRunningTool =
          turnPerms.length > 0 ||
          turn.toolTraces.some((tr) => tr.status === "running");
        const showThinkingCard =
          isRunning && !turn.reasoningText && !turn.content && !hasRunningTool;

        return (
          <div key={turn.id} className="agent-turn-group">
            {turn.reasoningText && (
              <ReasoningBlock
                text={turn.reasoningText}
                running={isRunning && !turn.content}
                showCaret={isRunning && !turn.content && !hasRunningTool}
                startedAt={turn.createdAt}
              />
            )}
            <AgentToolTraceCard
              traces={turn.toolTraces}
              onOpenDraft={onOpenDraft}
              onFocusApproval={onFocusApproval}
            />
            {onResolvePermission &&
              turnPerms.map((perm) => (
                <AgentPermissionCard
                  key={perm.requestId}
                  request={perm}
                  onResolve={onResolvePermission}
                />
              ))}
            {showThinkingCard && (
              <AgentThinkingIndicator startedAt={turn.createdAt} />
            )}
            {turn.content && (
              <div
                className="ai-chat-bubble assistant ai-markdown"
                data-streaming={isRunning ? "true" : "false"}
              >
                <Markdown {...aiMarkdownOptions}>{turn.content}</Markdown>
                {isRunning && (
                  <span className="agent-stream-caret" aria-hidden="true" />
                )}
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
