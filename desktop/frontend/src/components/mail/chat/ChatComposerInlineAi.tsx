import { useEffect, useMemo } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ComposeDraftState } from "../../../types/settings";
import { Icon } from "../../common/Icon";
import { useInlineComposeAi } from "../../compose/useInlineComposeAi";

export function ChatComposerInlineAi() {
  const { t } = useI18n();
  const { workspace, toastStore } = useApp();
  const chat = useChatView();

  const virtualDraft = useMemo<ComposeDraftState | null>(() => {
    if (!chat.inlineAiOpen || !chat.detail) return null;
    const baseSub =
      chat.anchorBubble?.normalizedTopic ||
      chat.detail.conversation.latestSubject ||
      chat.detail.conversation.displayName;
    const contextQuote = chat.anchorBubble?.cleanParagraphs.join("\n") || "";
    return {
      id: `chat-ai-${chat.selectedPeerKey || "peer"}`,
      mode: "reply",
      minimized: false,
      accountId: chat.composerAccountId,
      lockedAccount: false,
      to: [chat.detail.conversation.primaryEmail],
      cc: [],
      bcc: [],
      showCcBcc: false,
      subject: baseSub,
      body: chat.composerText.trim() || contextQuote,
      attachments: [],
      savedAt: "",
      inlineAiOpen: true,
    };
  }, [
    chat.anchorBubble,
    chat.composerAccountId,
    chat.composerText,
    chat.detail,
    chat.inlineAiOpen,
    chat.selectedPeerKey,
  ]);

  const ai = useInlineComposeAi(
    virtualDraft,
    () => workspace.setOverlay({ type: "settings", tab: "ai" }),
    toastStore.pushToast,
  );

  useEffect(() => {
    if (!chat.inlineAiOpen || ai.busy || ai.preview) return;
    const hasDraft = Boolean(chat.composerText.trim());
    ai.runAssist(
      hasDraft ? "polish" : "draft",
      "professional",
      "",
      hasDraft ? "formal" : "draft",
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chat.inlineAiOpen, chat.selectedPeerKey]);

  if (!chat.inlineAiOpen) return null;

  const closeCard = () => {
    ai.clearPreview();
    chat.setInlineAiOpen(false);
  };

  return (
    <div className="chat-inline-ai-card" aria-live="polite">
      <div className="chat-inline-ai-head">
        <div className="row" style={{ gap: 6 }}>
          <Icon name="sparkle" size={13} />
          <strong style={{ fontSize: 12 }}>{t("chat.inlineAiTitle")}</strong>
        </div>

        <div className="chat-inline-ai-presets">
          <button
            type="button"
            className={`chat-inline-ai-chip${ai.activePreset === "formal" ? " is-active" : ""}`}
            disabled={ai.busy}
            onClick={() => ai.runAssist("polish", "professional", "", "formal")}
          >
            {t("chat.inlineAiPresetPolish")}
          </button>
          <button
            type="button"
            className={`chat-inline-ai-chip${ai.activePreset === "concise" ? " is-active" : ""}`}
            disabled={ai.busy}
            onClick={() => ai.runAssist("shorten", "concise", "", "concise")}
          >
            {t("chat.inlineAiPresetConcise")}
          </button>
          <button
            type="button"
            className={`chat-inline-ai-chip${ai.activePreset === "draft" ? " is-active" : ""}`}
            disabled={ai.busy}
            onClick={() => ai.runAssist("draft", "professional", "", "draft")}
          >
            {t("chat.inlineAiPresetDraft")}
          </button>
          <button
            type="button"
            className="chat-capsule-chip-remove"
            aria-label={t("common.close")}
            onClick={closeCard}
          >
            <Icon name="x" size={12} />
          </button>
        </div>
      </div>

      <div className="chat-inline-ai-preview">
        {ai.busy && !ai.preview ? t("chat.inlineAiThinking") : ai.preview}
      </div>

      {ai.preview && !ai.busy && (
        <div className="chat-inline-ai-foot">
          <button
            type="button"
            className="chat-meta-pill-btn"
            onClick={ai.regenerate}
          >
            <Icon name="refresh" size={11} />
            <span>{t("chat.inlineAiRetry")}</span>
          </button>
          <div className="row" style={{ gap: 6 }}>
            <button
              type="button"
              className="chat-meta-pill-btn"
              onClick={() => {
                const cur = chat.composerText.trim();
                chat.setComposerText(
                  cur ? `${cur}\n${ai.preview.trim()}` : ai.preview.trim(),
                );
                closeCard();
              }}
            >
              {t("chat.inlineAiAppend")}
            </button>
            <button
              type="button"
              className="btn btn-sm btn-primary"
              onClick={() => {
                chat.setComposerText(ai.preview.trim());
                closeCard();
              }}
            >
              {t("chat.inlineAiReplace")}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
