import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { resolveMailSensitiveBlock } from "../../state/sensitiveGuardState";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { useTranslation } from "../mail/translation/TranslationContext";
import { AiInsightContent } from "./AiInsightContent";
import { AiPaneHeader } from "./AiPaneHeader";
import { AiPrivacyBadge } from "./AiPrivacyBadge";
import { AiResizeHandle, type AiResizeHandleProps } from "./AiResizeHandle";
import { AiSensitiveGuardCard } from "./AiSensitiveGuardCard";
import { AiStatusPanel } from "./AiStatusPanel";
import { summaryAction } from "./aiAnalysisPrompt";
import { useAiChatScroll } from "./useAiChatScroll";
import { useAiMailOnOpen } from "./useAiMailOnOpen";

const sendBtnStyle = { height: 26, padding: "0 10px", flexShrink: 0 };

export function AiPane({
  isDrawer,
  open,
  onClose,
  resize,
}: {
  isDrawer: boolean;
  open: boolean;
  onClose: () => void;
  resize: AiResizeHandleProps;
}) {
  const { lang, isEn, t: tr } = useI18n();
  const { workspace, mailStore, aiStore, requestAiAction } = useApp();
  const mail = mailStore.selectedMail;
  const mailId = mail?.id;
  const [prompt, setPrompt] = useState({ mailId, text: "" });
  const promptInput = prompt.mailId === mailId ? prompt.text : "";
  const setPromptInput = (text: string) => setPrompt({ mailId, text });
  const insight = aiStore.getInsight(mail);
  const chats = aiStore.getChats(mailId);
  const chatViewport = useAiChatScroll(
    mailId,
    aiStore.pendingMailId === mailId ? aiStore.pendingRequestId : undefined,
    chats.at(-1),
  );
  const result =
    aiStore.result.run?.mailId === mailId ? aiStore.result : undefined;
  const busy = aiStore.result.status === "processing";
  const t = useTranslation();
  const source = t.confirmedSource;
  const crossLang =
    Boolean(t.result) ||
    (t.language !== "auto" &&
      (isEn ? t.language !== "en" : !t.language.startsWith("zh")));
  const sensitiveBlock = resolveMailSensitiveBlock(
    mail,
    aiStore.sensitiveBlocks,
    lang,
  );
  const isOverridden = Boolean(
    mail &&
    sensitiveBlock?.tier === "soft" &&
    aiStore.overriddenSensitiveIds.has(mail.id),
  );
  const blocked = Boolean(
    sensitiveBlock && (sensitiveBlock.tier === "hard" || !isOverridden),
  );
  const isDisabledForMail = !workspace.settings.aiEnabled || !mail || blocked;
  useAiMailOnOpen(open, blocked);

  const handleSendPrompt = () => {
    const question = promptInput.trim();
    if (!question || busy || isDisabledForMail) return;
    requestAiAction(tr("ai.freeQuestionLabel"), { kind: "chat", question });
    setPromptInput("");
  };
  const handleAllowSensitiveOnce = () => {
    if (!mail || sensitiveBlock?.tier !== "soft") return;
    aiStore.allowSensitiveOnce(mail.id);
    aiStore.runAction(mail.id, summaryAction(source, false), true, true);
  };
  const [disabledTitle, disabledDesc] = !workspace.settings.aiEnabled
    ? [tr("ai.disabledTitle"), tr("ai.disabledDesc")]
    : [tr("ai.noMailTitle"), tr("ai.noMailDesc")];
  const placeholder = tr(
    isDisabledForMail
      ? "ai.askDisabledPlaceholder"
      : crossLang
        ? "ai.askForeignPlaceholder"
        : "ai.askPlaceholder",
  );

  return (
    <aside
      id="mail-ai-pane"
      className="panel-card ai-pane ai-slide-panel"
      aria-label={tr("ai.paneAria")}
    >
      <AiResizeHandle {...resize} />
      <AiPaneHeader
        isDrawer={isDrawer}
        resummarizeDisabled={isDisabledForMail || busy}
        onResummarize={() =>
          requestAiAction(tr("ai.resummarizeTip"), summaryAction(source, true))
        }
        onOpenSettings={() =>
          workspace.setOverlay({ type: "settings", tab: "ai" })
        }
        onClose={onClose}
      />
      <AiPrivacyBadge />

      <FadeScroll
        className="ai-scroll"
        surface={isDrawer ? "--bg-ai-surface" : "--bg-card"}
        label={tr("ai.scrollLabel")}
        viewportProps={chatViewport}
      >
        {!workspace.settings.aiEnabled || !mail ? (
          <div className="ai-status-box warning">
            <strong>{disabledTitle}</strong>
            <div style={{ lineHeight: 1.5 }}>{disabledDesc}</div>
          </div>
        ) : blocked && sensitiveBlock ? (
          <AiSensitiveGuardCard
            tier={sensitiveBlock.tier}
            reason={sensitiveBlock.reason}
            busy={busy}
            onAllowOnce={handleAllowSensitiveOnce}
          />
        ) : (
          <>
            <AiStatusPanel
              status={result?.status ?? "idle"}
              detail={result?.detail ?? ""}
              onRetry={() => {
                if (result?.run)
                  requestAiAction(
                    tr("ai.retryCurrentAction"),
                    result.run.action,
                  );
              }}
            />
            <AiInsightContent insight={insight} chats={chats} busy={busy} />
          </>
        )}
      </FadeScroll>

      <div className="ai-input-footer">
        <div className="ai-composer">
          <input
            type="text"
            value={promptInput}
            maxLength={8000}
            disabled={isDisabledForMail}
            onChange={(e) => setPromptInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.nativeEvent.isComposing)
                handleSendPrompt();
            }}
            placeholder={placeholder}
          />
          <button
            type="button"
            className="btn btn-primary btn-sm"
            style={sendBtnStyle}
            disabled={isDisabledForMail || busy || !promptInput.trim()}
            onClick={handleSendPrompt}
          >
            {tr("ai.sendBtn")}
          </button>
        </div>
        <div className="ai-footnote">{tr("ai.footnote")}</div>
      </div>
    </aside>
  );
}
