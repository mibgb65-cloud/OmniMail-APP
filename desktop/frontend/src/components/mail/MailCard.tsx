import { mailDragProps } from "../folders/messageDrag";
import { SenderAvatar } from "./SenderAvatar";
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
      className={`mail-card mail-message-row ${selected ? "selected" : ""} ${agentHighlighted ? "agent-highlighted" : ""} ${mail.unread ? "" : "read"}`}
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
      <span
        className="unread-dot"
        aria-hidden={!mail.unread || undefined}
        aria-label={mail.unread ? t("mailList.unreadDotAria") : undefined}
      />
      <div className="mail-card-leading">
        {showCheckbox ? (
          <Checkbox
            size="sm"
            checked={checked}
            ariaLabel={t("mailList.selectMailAria", {
              subject: displaySubject,
            })}
            onChange={onToggleCheck}
          />
        ) : (
          <SenderAvatar
            name={mail.senderName}
            email={mail.senderEmail}
            avatarTone={mail.avatarTone}
            avatarText={mail.avatarText}
            className="mail-card-avatar"
          />
        )}
      </div>
      <div className="mail-card-content">
        <div className="mail-card-top">
          <span className="mail-card-sender truncate" title={mail.senderName}>
            {mail.senderName || mail.senderEmail}
          </span>
          <div className="mail-card-tags">
            <span className="source-tag" title={mail.accountTag}>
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

        <div className="mail-card-subject-line">
          <div className="mail-card-subject truncate">{displaySubject}</div>
          <div className="mail-card-meta-right">
            {mail.statusBadge && (
              <span
                className="mail-status-text truncate"
                data-error={mail.folder === "outbox"}
                title={localizeText(mail.statusBadge)}
              >
                {localizeText(mail.statusBadge)}
              </span>
            )}
            {mail.attachments.length > 0 && (
              <span className="mail-meta-pill" title={attachmentText}>
                <Icon name="paperclip" size={13} />
                <span>{attachmentText}</span>
              </span>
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

        {!compact && (
          <div className="mail-card-snippet">{localizeText(mail.snippet)}</div>
        )}
        {mail.otp && <MailOtpInline mail={mail} variant="list" />}
        {mail.meetingInvite && (
          <MailInvitationBadges invite={mail.meetingInvite} />
        )}
      </div>
    </div>
  );
}
