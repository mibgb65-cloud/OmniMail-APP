import { SessionActivity, TurnTasks } from "./automation/TaskConversation";
import { useTaskConversation } from "./automation/useTaskConversation";
import { OmniTurn } from "./omni/OmniTurn";
import { OmniThinking } from "./omni/OmniThinking";
import { CodexQuestions } from "./codex/CodexQuestions";
import { TurnProgress, TurnUsage } from "./codex/TurnProgress";
import { TurnConnection } from "./AgentConnection";
import { ReasoningBlock } from "./AgentReasoning";
import { AiMarkdown } from "./AiMarkdown";
import { useI18n } from "../../i18n";
import type {
  AgentPermissionDecision,
  AgentToolPermissionRequest,
  AgentTurn,
} from "../../types/agent";
import { AgentEmptyWelcome } from "./AgentEmptyWelcome";
import { AgentPermissionCard } from "./AgentPermissionCard";
import { AgentToolTraceCard } from "./AgentToolTraceCard";
import { AgentTurnAttachments } from "./AgentTurnAttachments";

function skillLabel(id: string) {
  if (id === "reply-with-kb") return "/reply-with-library";
  return id.startsWith("codex:") ? "$" + id.slice(6) : "/" + id;
}

function stripLeadingSkillSlash(content: string, skillId?: string): string {
  if (!skillId) return content;
  const trimmed = content.trimStart();
  const prefix = trimmed.split(/\s+/, 1)[0].toLowerCase();
  const label = skillLabel(skillId).toLowerCase();
  if (
    prefix === label ||
    (prefix === "/reply-with-kb" && label === "/reply-with-library")
  )
    return trimmed.slice(prefix.length).trimStart();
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
  const { t, localizeText } = useI18n();
  const conversation = useTaskConversation();

  if (!turns.length && !conversation?.sessionRun) {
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
      <SessionActivity />
      {turns.map((turn) => {
        if (turn.role === "user") {
          const cleanBody = stripLeadingSkillSlash(turn.content, turn.skillId);
          return (
            <div
              key={turn.id}
              className="ai-chat-bubble user agent-user-bubble selectable"
              onContextMenu={(event) => {
                const selection = window.getSelection();
                if (
                  selection?.type === "Range" &&
                  selection.getRangeAt(0).intersectsNode(event.currentTarget)
                )
                  event.stopPropagation();
              }}
            >
              {turn.skillId && (
                <span className="agent-user-skill-tag">
                  {skillLabel(turn.skillId)}
                </span>
              )}
              <span>{cleanBody}</span>
              {!!turn.attachments?.length && (
                <AgentTurnAttachments attachments={turn.attachments} />
              )}
            </div>
          );
        }

        const isRunning = turn.id === latestRunningId;
        const omni = turn.progress?.omni;
        const active = isRunning && !turn.content && !omni?.waiting && omni;
        const statusMessage =
          turn.progress?.omni && !isRunning && turn.status !== "completed";
        const turnPerms = pendingPermissions.filter(
          (p) => p.turnId === turn.id,
        );
        const hasRunningTool =
          turnPerms.length > 0 ||
          turn.toolTraces.some((tr) => tr.status === "running");
        const thinking =
          isRunning &&
          !turn.progress?.requestId &&
          !turn.progress?.plan?.length &&
          !turn.content &&
          !hasRunningTool;

        const stage =
          thinking &&
          !turn.reasoningText?.trim() &&
          !turn.toolTraces.length &&
          turn.progress?.connectionStage;
        return (
          <div key={turn.id} className="agent-turn-group">
            {turn.progress && (
              <TurnProgress progress={turn.progress} running={isRunning} />
            )}
            {isRunning && turn.progress?.requestId && (
              <CodexQuestions
                key={turn.progress.requestId}
                progress={turn.progress}
                turnId={turn.id}
              />
            )}
            {active && <OmniThinking progress={active} />}
            <AgentToolTraceCard
              live={!!active}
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
            {!omni &&
              (stage ? (
                <TurnConnection stage={stage} />
              ) : (
                <ReasoningBlock text={turn.reasoningText} running={thinking} />
              ))}
            {turn.content &&
              !(turn.progress?.omni && turn.status === "interrupted") && (
                <AiMarkdown
                  className="ai-chat-bubble assistant ai-markdown"
                  text={
                    statusMessage ? localizeText(turn.content) : turn.content
                  }
                  streaming={isRunning}
                />
              )}
            {!isRunning && turn.progress?.usage && (
              <TurnUsage progress={turn.progress} />
            )}
            {turn.progress?.omni && (
              <OmniTurn turn={turn} progress={turn.progress.omni} />
            )}
            {!isRunning && <TurnTasks turn={turn.id} />}
            {!turn.progress?.omni && turn.status === "interrupted" && (
              <div className="text-xs text-muted">
                {t("agentCopilot.turnInterruptedTag")}
              </div>
            )}
            {!turn.progress?.omni && turn.status === "failed" && (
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
