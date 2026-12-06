import { useLayoutEffect, useRef } from "react";
import { useI18n } from "../../i18n";
import type { AgentSkillMeta } from "../../types/agent";
import { Icon } from "../common/Icon";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";
import { AgentSkillBar } from "./AgentSkillBar";

export function AgentComposerBox({
  skills,
  promptInput,
  selectedSkillId,
  isRunning,
  onChangePrompt,
  onSelectSkill,
  onClearSkill,
  onSend,
  onInterrupt,
}: {
  skills: AgentSkillMeta[];
  promptInput: string;
  selectedSkillId?: string;
  isRunning: boolean;
  onChangePrompt: (next: string) => void;
  onSelectSkill: (skill: AgentSkillMeta) => void;
  onClearSkill: () => void;
  onSend: () => void;
  onInterrupt: () => void;
}) {
  const { t } = useI18n();
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);

  useLayoutEffect(() => {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${Math.min(96, Math.max(36, el.scrollHeight))}px`;
  }, [promptInput]);

  const canSend = Boolean(promptInput.trim() || selectedSkillId);

  return (
    <div className="ai-input-footer agent-input-footer">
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

      <div className="ai-composer agent-composer-box">
        {selectedSkillId && (
          <div className="agent-composer-chip-row">
            <span className="agent-active-skill-chip">
              <code>/{selectedSkillId}</code>
              <button
                type="button"
                aria-label={t("agentCopilot.clearSkillChipAria")}
                onClick={onClearSkill}
              >
                <Icon name="x" size={10} />
              </button>
            </span>
          </div>
        )}

        <FadeTextarea
          ref={textareaRef}
          rows={1}
          maxLength={16000}
          value={promptInput}
          surface="--bg-card"
          frameClassName="agent-composer-textarea-frame"
          className="agent-composer-textarea"
          aria-label={t("agentCopilot.inputPlaceholder")}
          placeholder={t("agentCopilot.inputPlaceholder")}
          onChange={(e) => onChangePrompt(e.target.value)}
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              onSend();
            }
          }}
        />

        <div className="agent-composer-bar">
          <span className="agent-composer-guard">
            <Icon name="shield" size={11} />
            <span className="truncate">{t("agentCopilot.guardFootnote")}</span>
          </span>

          {isRunning ? (
            <button
              type="button"
              className="agent-interrupt-btn"
              onClick={onInterrupt}
            >
              {t("agentCopilot.interruptBtn")}
            </button>
          ) : (
            <button
              type="button"
              className="btn btn-primary btn-sm agent-send-btn"
              disabled={!canSend}
              onClick={onSend}
            >
              {t("agentCopilot.sendBtn")}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
