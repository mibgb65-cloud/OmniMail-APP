import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useEffect, useRef, useState } from "react";
import { Tooltip } from "../common/Tooltip";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { ComposeInlineAiPreview } from "./ComposeInlineAiPreview";
import {
  buildAppendedDraftBody,
  buildReplacedDraftBody,
  deriveComposeAiLockState,
  INLINE_AI_PRESETS,
  resolveInlineAiPhase,
} from "./composeInlineAiLogic";
import type { InlineComposeAiController } from "./useInlineComposeAi";

const presetIcons = {
  draft: "pencil",
  formal: "sparkle",
  concise: "minimize",
  translate_en: "language",
} as const;

export function ComposeInlineAiBar({ ai }: { ai: InlineComposeAiController }) {
  const { composeStore, toastStore } = useApp();
  const { t } = useI18n();
  const draft = composeStore.draft;
  const [promptBox, setPromptBox] = useState({ scopeId: "", text: "" });

  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (draft?.inlineAiOpen) input.current?.focus();
  }, [draft?.id, draft?.inlineAiOpen]);

  if (!draft?.inlineAiOpen) return null;

  const prompt = promptBox.scopeId === draft.id ? promptBox.text : "";
  const setPrompt = (text: string) => setPromptBox({ scopeId: draft.id, text });

  const { busy, preview, stopped, activePreset, canRegenerate } = ai;
  const lock = deriveComposeAiLockState(busy, activePreset);
  const phase = resolveInlineAiPhase(busy, preview);

  const submitPrompt = () => {
    const trimmed = prompt.trim();
    if (!trimmed || busy) return;
    ai.runAssist("draft", "professional", trimmed, "custom");
  };

  const handleReplace = () => {
    const next = buildReplacedDraftBody(preview);
    composeStore.updateDraft(next);
    ai.clearPreview();
    setPrompt("");
    toastStore.pushToast({ tone: "success", title: t("toasts.adoptedAiBody") });
  };

  const handleAppend = () => {
    const next = buildAppendedDraftBody(draft.body, draft.bodyHtml, preview);
    composeStore.updateDraft(next);
    ai.clearPreview();
    setPrompt("");
    toastStore.pushToast({
      tone: "success",
      title: t("compose.appendedAiBodyToast"),
    });
  };

  return (
    <div className="cia-bar" role="group" aria-label={t("compose.inlineAiCta")}>
      <div className="cia-controls-row">
        <div className="cia-presets">
          {INLINE_AI_PRESETS.map((preset) => (
            <Button
              key={preset.id}
              variant="ghost"
              size="sm"
              className="cia-preset-btn"
              data-active={lock.highlightedPreset === preset.id}
              disabled={lock.presetsDisabled}
              onClick={() =>
                ai.runAssist(preset.action, preset.tone, "", preset.id)
              }
            >
              <Icon name={presetIcons[preset.id]} size={14} />
              {t(preset.labelKey)}
            </Button>
          ))}
        </div>
        <div className="cia-prompt-wrap">
          <Input
            ref={input}
            variant="plain"
            type="text"
            className="cia-prompt-input"
            disabled={lock.promptDisabled}
            aria-label={t("compose.promptLabel")}
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            onFocus={(e) => {
              if (preview) e.currentTarget.select();
            }}
            onKeyDown={(e) => {
              if (
                e.key === "Enter" &&
                !e.nativeEvent.isComposing &&
                e.keyCode !== 229
              ) {
                e.preventDefault();
                submitPrompt();
              }
            }}
            placeholder={t(
              phase === "completed"
                ? "compose.continueRefineHint"
                : "compose.customPromptPlaceholder",
            )}
          />
          <Tooltip label={t("compose.inlineAiBanner")} placement="top">
            <span
              className="cia-scope"
              role="img"
              tabIndex={0}
              aria-label={t("compose.inlineAiBanner")}
            >
              <Icon name="info" size={15} />
            </span>
          </Tooltip>
          <Button
            variant="plain"
            className="cia-send-prompt-btn"
            disabled={busy || !prompt.trim()}
            aria-label={t("compose.sendPromptAria")}
            onClick={submitPrompt}
          >
            <Icon name="arrowUp" size={15} />
          </Button>
        </div>
      </div>
      {phase !== "idle" && (
        <ComposeInlineAiPreview
          phase={phase}
          preview={preview}
          stopped={stopped}
          canRegenerate={canRegenerate}
          onStop={ai.stopAssist}
          onReplace={handleReplace}
          onAppend={handleAppend}
          onRegenerate={ai.regenerate}
          onDiscard={ai.clearPreview}
        />
      )}
    </div>
  );
}
