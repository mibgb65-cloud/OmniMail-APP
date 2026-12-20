import { mailDragProps } from "../folders/messageDrag";
import { Badge } from "../ui/badge";
import { MailInvitationBadges } from "./MailInvitationBadges";
import { Button } from "../ui/button";
import { useEffect, useRef, type MouseEvent } from "react";
import { useI18n } from "../../i18n";
import type { MailItem } from "../../types/mail";
import { Checkbox } from "../common/Checkbox";
import { Icon } from "../common/Icon";
import { MailOtpInline } from "./otp/MailOtpInline";

interface MailCardProps {
  mail: MailItem;
  summarized: boolean;
  compact: boolean;
  selected: boolean;
  agentHighlighted?: boolean;
  checked: boolean;
  selectionMode: boolean;
  onSelect: () => void;
  onToggleCheck: () => void;
  onToggleStar?: () => void;
  onContextMenu: (e: MouseEvent<HTMLElement>) => void;
}

export function MailCard({
  mail,
  summarized,
  compact,
  selected,
  agentHighlighted = false,
  checked,
  selectionMode,
  onSelect,
  onToggleCheck,
  onToggleStar,
  onContextMenu,
}: MailCardProps) {
  const { t, formatTime, localizeText } = useI18n();
  const displaySubject = mail.subject.trim()
    ? localizeText(mail.subject)
    : t("common.noSubject");
  const attachmentText =
    mail.attachments.length > 1
      ? t("mailList.filesPill", { count: mail.attachments.length })
      : mail.attachments[0]?.ext || t("mailList.filesPill", { count: 1 });
  const rightMeta = mail.statusBadge
    ? {
        text: localizeText(mail.statusBadge),
        cls: mail.folder === "outbox" ? "pill-danger" : "pill-blue",
        showAttachmentIcon: false,
      }
    : mail.attachments.length > 0
      ? {
          text: attachmentText,
          cls: "pill-neutral",
          showAttachmentIcon: true,
        }
      : null;
  const starActionLabel = t(
    mail.starred ? "mailList.ctxUnstar" : "mailList.ctxStar",
  );

  const showCheckbox = selectionMode || checked;
  const cardRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (selected) {
      cardRef.current?.scrollIntoView?.({ block: "nearest" });
    }
  }, [selected]);

  return (
    <div
      ref={cardRef}
      {...mailDragProps(mail.id)}
      role="button"
      tabIndex={0}
      className={`mail-card ${selected ? "selected" : ""} ${agentHighlighted ? "agent-highlighted" : ""} ${mail.unread ? "" : "read"}`}
      onClick={onSelect}
      onContextMenu={onContextMenu}
      onKeyDown={(e) => {
        if (e.target !== e.currentTarget) return;
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          onSelect();
        }
      }}
    >
      <div className="mail-card-top">
        <div className="mail-card-sender">
          {showCheckbox && (
            <Checkbox
              size="sm"
              checked={checked}
              ariaLabel={t("mailList.selectMailAria", {
                subject: displaySubject,
              })}
              onChange={onToggleCheck}
            />
          )}
          <span
            className="unread-dot"
            aria-hidden={!mail.unread || undefined}
            aria-label={mail.unread ? t("mailList.unreadDotAria") : undefined}
          />
          <span className="truncate">{mail.senderName}</span>
        </div>
        <span className="mail-card-time">{formatTime(mail.timeText)}</span>
        <Button
          variant="plain"
          className="mail-card-more"
          aria-label={t("reader.moreActionsTip")}
          aria-haspopup="menu"
          onClick={(event) => {
            event.stopPropagation();
            onContextMenu(event);
          }}
        >
          <Icon name="more" size={15} />
        </Button>
      </div>

      <div className="mail-card-subject">{displaySubject}</div>
      {!compact && (
        <div className="mail-card-snippet">{localizeText(mail.snippet)}</div>
      )}
      {mail.otp && <MailOtpInline mail={mail} variant="list" />}
      {mail.meetingInvite && (
        <MailInvitationBadges invite={mail.meetingInvite} />
      )}

      <div className="mail-card-bottom">
        <div className="mail-card-tags">
          <span className="source-tag" data-provider={mail.provider}>
            <span className="truncate">{mail.accountTag}</span>
          </span>
          {summarized && (
            <span
              className="mail-summary-badge"
              title={t("mailList.aiSummaryBadge")}
            >
              <Icon name="omniAi" size={12} />
              <span>{t("mailList.aiSummaryBadge")}</span>
            </span>
          )}
        </div>
        <div className="mail-card-meta-right">
          {mail.statusBadge && !compact && mail.attachments.length > 0 && (
            <Icon name="paperclip" size={12} />
          )}
          {rightMeta && (
            <Badge variant="base" className={`mail-meta-pill ${rightMeta.cls}`}>
              {rightMeta.showAttachmentIcon && (
                <Icon name="paperclip" size={11} />
              )}
              <span className="truncate">{rightMeta.text}</span>
            </Badge>
          )}
          {onToggleStar ? (
            <Button
              variant="plain"
              className={`mail-card-star-btn${mail.starred ? " is-starred" : ""}`}
              aria-pressed={mail.starred}
              aria-label={starActionLabel}
              title={starActionLabel}
              onClick={(e) => {
                e.stopPropagation();
                onToggleStar();
              }}
            >
              <Icon name="star" size={13} />
            </Button>
          ) : (
            mail.starred && (
              <span
                className="mail-card-star-indicator"
                role="img"
                aria-label={t("mailList.starredPill")}
              >
                <Icon name="star" size={13} />
              </span>
            )
          )}
        </div>
      </div>
    </div>
  );
}
