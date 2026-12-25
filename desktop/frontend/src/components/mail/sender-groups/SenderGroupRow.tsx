import { useEffect, useRef, type MouseEvent } from "react";
import { useI18n } from "../../../i18n";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { SenderAvatar } from "../SenderAvatar";
import "./sender-group.css";

export function SenderGroupRow({
  mail,
  compact,
  selected,
  onOpen,
  onMenu,
}: {
  mail: MailItem;
  compact: boolean;
  selected: boolean;
  onOpen: () => void;
  onMenu: (event: MouseEvent<HTMLElement>) => void;
}) {
  const { t, formatTime, localizeText } = useI18n();
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (selected) ref.current?.scrollIntoView?.({ block: "nearest" });
  }, [selected]);
  const group = mail.senderGroup;
  if (!group) return null;
  const sender = mail.senderName || mail.senderEmail;
  const count = t("folders.groupCount", { count: group.count });
  const unread = group.unread
    ? t("folders.groupUnread", { count: group.unread })
    : "";
  const subject = mail.subject.trim()
    ? localizeText(mail.subject)
    : t("common.noSubject");
  return (
    <div
      ref={ref}
      className={`mail-card mail-message-row sender-group-row ${selected ? "selected" : ""} ${unread ? "" : "read"}`}
      onContextMenu={onMenu}
    >
      {unread && <span className="unread-dot" aria-hidden="true" />}
      <Button
        variant="plain"
        className="sender-group-open"
        onClick={onOpen}
        aria-label={[t("folders.openGroup"), sender, count, unread, subject]
          .filter(Boolean)
          .join(" · ")}
        title={[sender, mail.senderEmail].filter(Boolean).join(" · ")}
      />
      <div className="mail-card-leading">
        <SenderAvatar
          name={mail.senderName}
          email={mail.senderEmail}
          avatarTone={mail.avatarTone}
          avatarText={mail.avatarText}
          className="mail-card-avatar"
        />
      </div>
      <div className="mail-card-content">
        <div className="mail-card-top">
          <span className="mail-card-sender">
            <span className="truncate">{sender}</span>
          </span>
          <span className="sender-group-count">{count}</span>
          <span className="mail-card-time">{formatTime(mail.timeText)}</span>
          <Button
            variant="plain"
            className="mail-card-more"
            aria-label={t("reader.moreActionsTip")}
            aria-haspopup="menu"
            onClick={onMenu}
          >
            <Icon name="more" size={15} />
          </Button>
        </div>
        <div className="mail-card-subject-line">
          <span className="mail-card-subject truncate">{subject}</span>
          <span className="sender-group-unread">
            {unread}
            <Icon name="chevronRight" size={14} />
          </span>
        </div>
        {!compact && (
          <div className="mail-card-snippet">{mail.senderEmail}</div>
        )}
      </div>
    </div>
  );
}
