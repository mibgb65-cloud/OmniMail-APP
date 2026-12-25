import { Button } from "../../ui/button";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Tooltip } from "../../common/Tooltip";
import { QuickReplyHeader } from "./QuickReplyHeader";
import { QuickReplyTargetBar } from "./QuickReplyTargetBar";
import { QuickReplyTrigger } from "./QuickReplyTrigger";
import { useQuickReplyTarget } from "./useQuickReplyTarget";

const iconBtnStyle = { width: 26, height: 26, flexShrink: 0 };

export interface QuickReplyBoxProps {
  mail: MailItem;
  expanded?: boolean;
  onExpandedChange?: (open: boolean) => void;
  hideCollapsedTrigger?: boolean;
}

export function QuickReplyBox({
  mail,
  expanded,
  onExpandedChange,
  hideCollapsedTrigger = false,
}: QuickReplyBoxProps) {
  const { t } = useI18n();
  const app = useApp();
  const { viewport, workspace, composeStore } = app;
  const [localExpandedMailId, setLocalExpandedMailId] = useState<string | null>(
    null,
  );
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const target = useQuickReplyTarget(mail, t);

  const isControlled = expanded !== undefined;
  const expandedForMail = isControlled
    ? expanded
    : localExpandedMailId === mail.id;
  const setExpanded = (open: boolean) => {
    if (isControlled) {
      onExpandedChange?.(open);
    } else {
      setLocalExpandedMailId(open ? mail.id : null);
    }
  };

  const account =
    workspace.accounts.find((a) => a.id === mail.accountId) ??
    workspace.accounts[0];
  const hasText = Boolean(composeStore.quickReplyText.trim());
  const receiveOnly = account?.sendMode === "receive-only";
  const isOpen = expandedForMail || hasText || target.editing;
  const showCollapse = !hasText && !target.editing;

  useEffect(() => {
    if (expandedForMail) textareaRef.current?.focus();
  }, [expandedForMail, mail.id]);

  const handleOpenFullCompose = () => {
    const draftBody = composeStore.quickReplyText;
    const prefillTo = target.resolveForFullCompose();
    composeStore.openReplyCompose(
      mail,
      "reply",
      workspace.settings.lockReplyToOriginalAccount,
      {
        body: draftBody || undefined,
        prefillTo: prefillTo.length > 0 ? prefillTo : undefined,
      },
    );
    if (draftBody) composeStore.setQuickReplyText("");
    target.resetTarget();
    setExpanded(false);
  };

  const handleSend = () => {
    const body = composeStore.quickReplyText.trim();
    if (!body || receiveOnly) return;
    const recipients = target.resolveForSend();
    if (!recipients || recipients.length === 0) {
      if (!target.editing) target.startEdit();
      return;
    }
    app.sendMailWithUndo({
      accountId: mail.accountId,
      to: recipients,
      subject: `Re: ${mail.subject.replace(/^Re:\s*/i, "")}`,
      body,
      replyToMailId: mail.id,
    });
    composeStore.setQuickReplyText("");
    target.resetTarget();
    setExpanded(false);
  };

  if (!isOpen) {
    if (hideCollapsedTrigger) return null;
    return (
      <div className="quick-reply-wrap is-collapsed">
        <QuickReplyTrigger mail={mail} onExpand={() => setExpanded(true)} />
      </div>
    );
  }

  const fullComposeTip = t("reader.quickReplyFullComposeTip");

  return (
    <div className="quick-reply-wrap is-open">
      <div className="quick-reply-box">
        <QuickReplyHeader
          senderName={mail.senderName}
          account={account}
          fallbackProvider={mail.provider}
          showCollapse={showCollapse}
          onCollapse={() => setExpanded(false)}
        />

        <QuickReplyTargetBar
          target={target}
          onOpenFullCompose={handleOpenFullCompose}
        />

        <FadeTextarea
          ref={textareaRef}
          frameClassName="quick-reply-textarea-frame"
          surface="--quick-reply-surface"
          aria-label={t("reader.quickReplyAria")}
          className="quick-reply-textarea"
          value={composeStore.quickReplyText}
          onChange={(e) => composeStore.setQuickReplyText(e.target.value)}
          placeholder={t("reader.quickReplyPlaceholder")}
          onKeyDown={(e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
              e.preventDefault();
              handleSend();
            } else if (e.key === "Escape" && showCollapse) {
              e.preventDefault();
              setExpanded(false);
            }
          }}
        />

        <div className="row-between" style={{ gap: 8 }}>
          <div className="row" style={{ gap: 6, minWidth: 0 }}>
            <Tooltip label={fullComposeTip} placement="top">
              <Button
                variant="icon"
                style={iconBtnStyle}
                aria-label={fullComposeTip}
                onMouseDown={(e) => e.preventDefault()}
                onClick={handleOpenFullCompose}
              >
                <Icon name="paperclip" size={14} />
              </Button>
            </Tooltip>
            {receiveOnly && (
              <span className="text-xs text-muted truncate">
                {t("onboarding.oauthOutlookSendBlocked")}
              </span>
            )}
          </div>

          <div className="row" style={{ gap: 8, flexShrink: 0 }}>
            {viewport === "wide" && <span className="kbd">Ctrl + Enter</span>}
            <Button
              size="sm"
              disabled={!hasText || receiveOnly || !target.canSendTarget}
              onMouseDown={(e) => e.preventDefault()}
              onClick={handleSend}
            >
              <span>{t("reader.sendBtn")}</span>
              <Icon name="send" size={13} />
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}
