import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Button } from "../../ui/button";
import { AgentHandoff } from "../omni/AgentHandoff";
import { MailChatHistory } from "./MailChatHistory";
import { MailMemoryPanel } from "./MailMemoryPanel";
import {
  AiSensitiveGuardCard,
  AiSensitiveOverrideBar,
} from "../AiSensitiveGuardCard";
import { AiStatusPanel } from "../AiStatusPanel";
import { useAiChatScroll } from "../useAiChatScroll";
import type { MailBlock } from "./ReaderAiResult";
import type { useMailQuestion } from "./useMailQuestion";

export function MailQuestion({
  mail,
  chat,
  foreign,
  block,
}: {
  mail: MailItem;
  chat: ReturnType<typeof useMailQuestion>;
  foreign: boolean;
  block: MailBlock;
}) {
  const { t, localizeText } = useI18n();
  const { aiStore, requestAiAction, workspace } = useApp();
  const { result } = aiStore;
  const chats = aiStore.getChats(mail.id);
  const [memoryOpen, setMemoryOpen] = useState(false);
  const input = useRef<HTMLTextAreaElement>(null);
  const scroll = useAiChatScroll(
    mail.id,
    aiStore.pendingRequestId,
    chats.at(-1),
    chat.mode === "open" && !memoryOpen,
  );
  const run =
    result.run?.mailId === mail.id && result.run.action.kind === "chat"
      ? result.run
      : undefined;
  const busy = result.status === "processing";
  const open = chat.mode === "open";
  const subject = localizeText(mail.subject.trim()) || t("common.noSubject");
  const canSend = !busy && !!chat.text.trim() && !block;
  useLayoutEffect(() => {
    if (open && workspace.overlay.type === "none" && !block)
      input.current?.focus({ preventScroll: true });
  }, [open, workspace.overlay.type, block]);
  const send = () => {
    if (!canSend) return;
    setMemoryOpen(false);
    requestAiAction(t("ai.freeQuestionLabel"), {
      kind: "chat",
      question: chat.text.trim(),
    });
  };
  return (
    <section
      role="dialog"
      aria-label={t("ai.chatTitle")}
      className="mail-question"
      hidden={!open}
    >
      <div className="mail-question-head">
        <Icon name="omniAi" size={20} />
        <div className="mail-question-title" title={subject}>
          <strong>{t("ai.chatTitle")}</strong>
          <span className="truncate">{subject}</span>
        </div>
        {!block && <AgentHandoff mail={mail} chat={chat} disabled={busy} />}
        {!block && (
          <Button
            variant="iconCompact"
            aria-label={t("ai.memory")}
            title={t("ai.memoryPreview")}
            aria-pressed={memoryOpen}
            disabled={busy}
            onClick={() => setMemoryOpen(!memoryOpen)}
          >
            <Icon name="history" size={16} />
          </Button>
        )}
        {(["minimizeChat", "closeChat"] as const).map((key) => (
          <Button
            key={key}
            variant="iconCompact"
            aria-label={t(`ai.${key}`)}
            title={t(`ai.${key}`)}
            onClick={key === "closeChat" ? chat.close : chat.minimize}
          >
            <Icon name={key === "closeChat" ? "x" : "minus"} size={15} />
          </Button>
        ))}
      </div>
      {!block && memoryOpen && open ? (
        <MailMemoryPanel
          mailId={mail.id}
          question={chat.text.trim()}
          onClose={() => setMemoryOpen(false)}
        />
      ) : (
        <FadeScroll
          className="mail-question-history selectable"
          surface="--bg-popover"
          aria-live="polite"
          label={t("ai.scrollLabel")}
          viewportProps={scroll.viewportProps}
        >
          {block ? (
            <AiSensitiveGuardCard
              tier={block.tier}
              reason={block.reason}
              busy={busy}
              onAllowOnce={() => aiStore.allowSensitiveOnce(mail.id)}
            />
          ) : (
            <>
              {aiStore.isSensitiveOverridden(mail.id) && (
                <AiSensitiveOverrideBar
                  onRevoke={() => aiStore.revokeSensitiveOverride(mail.id)}
                />
              )}
              <MailChatHistory
                key={chats[0]?.id}
                mailId={mail.id}
                chats={chats}
                anchorBeforePrepend={scroll.anchorBeforePrepend}
              />
              {run && (
                <AiStatusPanel
                  status={result.status}
                  detail={result.detail}
                  onRetry={() =>
                    requestAiAction(t("ai.retryCurrentAction"), run.action)
                  }
                />
              )}
            </>
          )}
        </FadeScroll>
      )}
      {!block && (
        <div className="mail-question-form">
          <FadeTextarea
            ref={input}
            className="mail-question-text"
            surface="--bg-popover"
            rows={3}
            maxLength={8000}
            aria-label={t("ai.freeQuestionLabel")}
            placeholder={t(
              foreign ? "ai.askForeignPlaceholder" : "ai.askPlaceholder",
            )}
            value={chat.text}
            onChange={(e) => chat.setText(e.target.value)}
            onKeyDown={(e) => {
              if (
                e.key === "Enter" &&
                !e.shiftKey &&
                !e.nativeEvent.isComposing
              ) {
                e.preventDefault();
                send();
              }
            }}
          />
          <Button
            variant="plain"
            className="mail-question-send"
            aria-label={t("ai.sendBtn")}
            disabled={!canSend}
            onClick={send}
          >
            <Icon name="arrowUp" size={16} />
          </Button>
        </div>
      )}
    </section>
  );
}
