import { useTaskModel } from "./automation/useTaskConversation";
import { AgentModelPicker } from "./AgentModelPicker";
import { EffortPicker } from "./codex/EffortPicker";
import type { useComposer } from "./codex/useComposer";
import { useApp } from "../../state/AppContext";

export function AgentComposerModelControls({
  composer,
  isRunning,
}: {
  composer: ReturnType<typeof useComposer>;
  isRunning: boolean;
}) {
  const { agentStore, workspace } = useApp();
  const omni = agentStore.activeEngine === "omni";
  const pinned = useTaskModel();
  return (
    <div className="agent-model-controls">
      {pinned ? (
        <span className="text-xs truncate" title={pinned}>
          {pinned}
        </span>
      ) : (
        <AgentModelPicker
          compact
          key={agentStore.activeSessionId}
          disabled={(!omni && isRunning) || composer.sending}
          value={
            omni ? (workspace.settings.agentOmniModel ?? "") : composer.model
          }
          defaultModel={
            omni
              ? workspace.settings.aiModel
              : agentStore.activeEngineStatus?.defaultModel
          }
          models={composer.models}
          onChange={composer.changeModel}
        />
      )}
      {!isRunning && !pinned && (
        <EffortPicker
          omni={omni}
          effort={composer.effort}
          efforts={composer.efforts}
          defaultEffort={composer.defaultEffort}
          setChoice={composer.setChoice}
          disabled={composer.sending}
        />
      )}
    </div>
  );
}
