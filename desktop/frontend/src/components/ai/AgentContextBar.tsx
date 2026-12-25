import { emitAgentEvent } from "../../state/agentEventDispatch";
import { useApp } from "../../state/AppContext";
import { Button } from "../ui/button";
import { showCompanion } from "./collaboration/useCompanion";
import type { RefObject } from "react";
import { useI18n } from "../../i18n";
import type { AgentSkillMeta } from "../../types/agent";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { AgentSkillBar } from "./AgentSkillBar";
import { AgentKnowledgeBanner } from "./AgentKnowledgeBanner";
import type { useComposer } from "./codex/useComposer";
import { AgentMcpTools } from "./mcp/AgentMcpTools";

export function AgentContextBar({
  composer,
  skills,
  isRunning,
  textareaRef,
}: {
  composer: ReturnType<typeof useComposer>;
  skills: AgentSkillMeta[];
  isRunning: boolean;
  textareaRef: RefObject<HTMLTextAreaElement | null>;
}) {
  const { t } = useI18n();
  const { agentStore } = useApp();
  const latest = [...(agentStore?.activeTurns ?? [])]
    .reverse()
    .find((turn) => turn.role === "assistant");
  const {
    promptInput,
    selectedSkillId,
    handleSelectSkill: onSelectSkill,
  } = composer;
  return (
    <div className="agent-context-bar">
      <AgentSkillBar
        skills={skills}
        promptInput={promptInput}
        selectedSkillId={selectedSkillId}
        disabled={isRunning}
        onSelectSkill={(skill) => {
          onSelectSkill(skill);
          textareaRef.current?.focus();
        }}
      />
      {agentStore?.activeEngine !== "omni" && (
        <AgentMcpTools
          disabled={composer.sending}
          input={textareaRef}
          prompt={promptInput}
          onChange={composer.setPromptInput}
        />
      )}
      <AgentKnowledgeBanner />
      {latest && (
        <Tooltip label={t("collab.reopen")}>
          <Button
            variant="plain"
            className="companion-reopen"
            aria-label={t("collab.reopen")}
            onClick={() => emitAgentEvent(showCompanion, { turnId: latest.id })}
          >
            <Icon name="eye" size={16} />
          </Button>
        </Tooltip>
      )}
      {agentStore?.activeEngine !== "omni" && (
        <Tooltip label={t("agentCopilot.guardFootnote")}>
          <span
            className="agent-composer-guard"
            tabIndex={0}
            role="img"
            aria-label={t("agentCopilot.guardFootnote")}
          >
            <Icon name="shield" size={15} />
          </span>
        </Tooltip>
      )}
    </div>
  );
}
