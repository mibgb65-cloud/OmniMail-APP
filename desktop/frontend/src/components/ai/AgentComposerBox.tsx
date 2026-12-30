import { ReferencePicker } from "./references/ReferencePicker";
import { useReferencePicker } from "./references/useReferencePicker";
import { SelectedSkill } from "./codex/SelectedSkill";
import { QueuedTurns } from "./codex/QueuedTurns";
import { Button } from "../ui/button";
import { useLayoutEffect, useRef } from "react";
import { useI18n } from "../../i18n";
import type { AgentModelOption, AgentSkillMeta } from "../../types/agent";
import { Icon } from "../common/Icon";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";
import { AgentModelPicker } from "./AgentModelPicker";
import { OmniApprovalPicker } from "./omni/OmniApprovalPicker";
import { AgentUploadButtons } from "./AgentUploadButtons";
import { useOmniUploads } from "./omni/useOmniUploads";
import { useAgentComposerDrop } from "./useAgentComposerDrop";
import { AgentContextBar } from "./AgentContextBar";
import { AgentComposerDropOverlay } from "./AgentComposerDropOverlay";

import { EffortPicker } from "./codex/EffortPicker";
import type { useComposer } from "./codex/useComposer";
import { useApp } from "../../state/AppContext";

export function AgentComposerBox({
  skills,
  composer,
  defaultModel,
  models,
  isRunning,
  onChangeModel,
  onInterrupt,
}: {
  skills: AgentSkillMeta[];
  composer: ReturnType<typeof useComposer>;
  defaultModel?: string;
  models?: AgentModelOption[];
  isRunning: boolean;
  onChangeModel: (m: string) => void;
  onInterrupt: () => void;
}) {
  const { t } = useI18n();
  const { agentStore } = useApp();
  const {
    promptInput,
    selectedSkillId,
    model: selectedModel,
    setPromptInput: onChangePrompt,
  } = composer;
  const onClearSkill = () => composer.setSelectedSkillId(undefined);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);

  const picker = useReferencePicker(textareaRef, promptInput, onChangePrompt);
  const uploads = useOmniUploads();
  const uploadDisabled = composer.sending || agentStore.maintaining;
  const drop = useAgentComposerDrop(uploads, uploadDisabled);
  useLayoutEffect(() => {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${Math.min(96, Math.max(36, el.scrollHeight))}px`;
  }, [promptInput]);

  const canSend =
    !composer.paused && Boolean(promptInput.trim() || selectedSkillId);
  const hint = t(
    composer.paused
      ? "omni.wait"
      : composer.canSteer
        ? "codexUi.steerHint"
        : "codexUi.compose",
  );

  return (
    <div className="ai-input-footer agent-input-footer">
      <QueuedTurns items={composer.items} />
      <AgentContextBar
        composer={composer}
        skills={skills}
        isRunning={isRunning}
        textareaRef={textareaRef}
      />
      <div {...drop.dropZoneProps}>
        <AgentComposerDropOverlay visible={drop.dragging} />
        <ReferencePicker picker={picker} composer={composer} />
        <SelectedSkill
          selectedSkillId={selectedSkillId}
          onClearSkill={onClearSkill}
        />
        <FadeTextarea
          ref={textareaRef}
          rows={1}
          maxLength={16000}
          value={promptInput}
          surface="--bg-card"
          frameClassName="agent-composer-textarea-frame"
          className="agent-composer-textarea"
          aria-label={hint}
          readOnly={composer.sending}
          placeholder={hint}
          aria-controls={picker.open ? picker.listId : undefined}
          aria-activedescendant={
            picker.open && picker.options.items.length
              ? picker.listId + "-" + picker.index
              : undefined
          }
          onChange={(e) => {
            onChangePrompt(e.target.value);
            picker.inspect(e.currentTarget);
          }}
          onClick={(e) => picker.inspect(e.currentTarget)}
          onKeyDown={(e) => {
            if (picker.onKeyDown(e)) return;
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              if (!isRunning || composer.canSteer) void composer.handleSend();
            }
          }}
        />

        <div className="agent-composer-bar" data-running={isRunning}>
          <div className="agent-composer-left">
            <AgentUploadButtons disabled={uploadDisabled} />
            {agentStore?.activeEngine === "omni" ? (
              <OmniApprovalPicker
                key={agentStore.activeSessionId}
                model={selectedModel}
                disabled={composer.sending}
              />
            ) : (
              <AgentModelPicker
                compact
                disabled={isRunning || composer.sending}
                value={selectedModel}
                defaultModel={defaultModel}
                models={models}
                onChange={onChangeModel}
              />
            )}
            {!isRunning && (
              <EffortPicker
                omni={agentStore.activeEngine === "omni"}
                effort={composer.effort}
                efforts={composer.efforts}
                defaultEffort={composer.defaultEffort}
                setChoice={composer.setChoice}
                disabled={composer.sending}
              />
            )}
          </div>

          <div className="agent-composer-actions">
            {isRunning && composer.canQueue && (
              <Button
                variant="ghost"
                size="sm"
                disabled={!promptInput.trim() || composer.sending}
                onClick={composer.enqueue}
              >
                {t("codexUi.queue")}
              </Button>
            )}
            {isRunning && (
              <Button
                variant="plain"
                className="agent-interrupt-btn"
                aria-label={t("agentCopilot.interruptBtn")}
                title={t("codexUi.stop")}
                onClick={onInterrupt}
              >
                <Icon name="square" size={16} />
              </Button>
            )}
            {(!isRunning || composer.canSteer) && (
              <Button
                size="sm"
                className="agent-send-btn"
                disabled={
                  !canSend || composer.sending || agentStore.maintaining
                }
                onClick={() => void composer.handleSend()}
                aria-label={t(
                  isRunning ? "codexUi.steer" : "agentCopilot.sendBtn",
                )}
              >
                {isRunning ? (
                  t("codexUi.steer")
                ) : (
                  <Icon name="arrowUp" size={19} />
                )}
              </Button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
