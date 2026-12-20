import { useLayoutEffect, useRef } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Button } from "../../ui/button";
import { AiMarkdown } from "../AiMarkdown";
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
  const input = useRef<HTMLTextAreaElement>(null);
  const scroll = useAiChatScroll(
    mail.id,
    aiStore.pendingRequestId,
    chats.at(-1),
    chat.mode === "open",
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
    requestAiAction(t("ai.freeQuestionLabel"), {
      kind: "chat",
      question: chat.text.trim(),
    });
  };
  return (
    <>
      {!open && (
        <Button
          variant="plain"
          className="mail-question-restore"
          onClick={chat.toggle}
        >
          <Icon name="omniAi" size={18} />
          {t("ai.chatTitle")}
          {chat.waiting && <Icon name="clock" size={14} />}
        </Button>
      )}
      <section
        role="dialog"
        aria-label={t("ai.chatTitle")}
        className="mail-question"
        hidden={!open}
      >
        <div className="mail-question-head">
          <Icon name="omniAi" size={20} />
          <strong>{t("ai.chatTitle")}</strong>
          <span className="truncate" title={subject}>
            {subject}
          </span>
          <Button
            variant="iconCompact"
            aria-label={t("ai.minimizeChat")}
            title={t("ai.minimizeChat")}
            onClick={chat.minimize}
          >
            <Icon name="minus" size={16} />
          </Button>
          <Button
            variant="iconCompact"
            aria-label={t("ai.closeChat")}
            title={t("ai.closeChat")}
            onClick={chat.close}
          >
            <Icon name="x" size={15} />
          </Button>
        </div>
        <FadeScroll
          className="mail-question-history selectable"
          aria-live="polite"
          label={t("ai.scrollLabel")}
          viewportProps={scroll}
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
              {chats.map((turn) => (
                <div key={turn.id} className={"ai-chat-bubble " + turn.role}>
                  {turn.role === "assistant" ? (
                    <AiMarkdown text={turn.content} />
                  ) : (
                    turn.content
                  )}
                </div>
              ))}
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
        {!block && (
          <div className="mail-question-form">
            <FadeTextarea
              ref={input}
              className="mail-question-text"
              rows={2}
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
    </>
  );
}
