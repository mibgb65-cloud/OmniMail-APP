import { SenderAvatar } from "../SenderAvatar";
import { Button } from "../../ui/button";
import { useState, type MouseEvent } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem, ThreadMessage } from "../../../types/mail";
import type { DarkHtmlMode, ThemeMode } from "../../../types/settings";
import { Icon } from "../../common/Icon";
import type { BodyTranslation } from "../translation/translatedText";
import { PlainTextBody } from "./PlainTextParagraph";
import { ReaderDetailHeaders } from "./ReaderDetailHeaders";
import { ReaderRecipientSummaryRow } from "./ReaderRecipientSection";
import { SafeMailHtmlView } from "./SafeMailHtmlView";
import {
  useReaderImageHandlers,
  useReaderLinkHandlers,
} from "./useReaderLinkHandlers";

interface ReaderThreadCardProps {
  mail: MailItem;
  msg: ThreadMessage;
  theme: ThemeMode;
  htmlThemeMode: DarkHtmlMode;
  isSelected: boolean;
  translation?: BodyTranslation;
}

export function ReaderThreadCard({
  mail,
  msg,
  theme,
  htmlThemeMode,
  isSelected,
  translation,
}: ReaderThreadCardProps) {
  const { t, formatTime, localizeText } = useI18n();
  const { mailStore } = useApp();
  const canToggle = mail.messages.length > 1;
  const [expanded, setExpanded] = useState<boolean>();
  const isExpanded = !canToggle || (expanded ?? isSelected);
  const toggleLabel = t(
    isExpanded ? "reader.collapseMessage" : "reader.expandMessage",
    { sender: msg.senderName || msg.senderEmail },
  );
  const [showDetailHeaders, setShowDetailHeaders] = useState(false);
  const { onMailto, onExternalLink } = useReaderLinkHandlers(
    mail.securityWarning?.level === "danger",
  );
  const { onOpenImage, onRetryInlineCid } = useReaderImageHandlers(
    mail.attachments,
  );
  const paragraphs =
    msg.bodyParagraphs.length > 0
      ? msg.bodyParagraphs
      : [t("common.emptyMailBody")];
  const effectiveBcc =
    msg.bcc ?? (mail.messages.length <= 1 ? mail.bcc : undefined);

  function toggleMessage(event: MouseEvent<HTMLElement>) {
    const { target, currentTarget } = event;
    if (
      target !== currentTarget &&
      !(target as Element).closest(".thread-card-head")
    )
      return;
    // 拖选地址时保留正文。快速连点也会选中文字，第二次点击仍应切换。
    if (event.detail === 1 && window.getSelection()?.type === "Range") return;
    setExpanded(!isExpanded);
  }

  return (
    <article
      data-single={!canToggle}
      className={`thread-card ${isExpanded ? "" : "collapsed"}`}
      aria-current={isSelected || undefined}
      onClick={canToggle ? toggleMessage : undefined}
    >
      <div className="thread-card-head">
        <div className="thread-identity">
          <SenderAvatar
            name={msg.senderName}
            email={msg.senderEmail}
            className="reader-sender-avatar"
          />
          <div style={{ minWidth: 0, flex: 1 }}>
            <div className="row" style={{ gap: 6, minWidth: 0 }}>
              <strong className="thread-sender truncate" title={msg.senderName}>
                {msg.senderName}
              </strong>
              <span className="thread-email truncate" title={msg.senderEmail}>
                &lt;{msg.senderEmail}&gt;
              </span>
            </div>
            <ReaderRecipientSummaryRow
              suffixText={canToggle ? undefined : mail.accountTag}
              to={msg.recipients}
              cc={msg.cc}
              bcc={effectiveBcc}
              canExpand={isExpanded}
              alwaysAllowDetailToggle
              expanded={showDetailHeaders}
              onToggle={() => setShowDetailHeaders((v) => !v)}
            />
          </div>
        </div>

        <div className="thread-actions">
          <span className="thread-time">{formatTime(msg.timeText)}</span>
          {isSelected && (
            <Button
              variant="icon"
              className="thread-star-btn"
              aria-pressed={mail.starred}
              onClick={(e) => {
                e.stopPropagation();
                mailStore.toggleStar([mail.id]);
              }}
              aria-label={t(
                mail.starred ? "reader.unstarAria" : "reader.starAria",
              )}
            >
              <Icon name="star" size={15} />
            </Button>
          )}
          {canToggle && (
            <Button
              variant="icon"
              className="thread-toggle-btn"
              aria-expanded={isExpanded}
              aria-label={toggleLabel}
              title={toggleLabel}
            >
              <Icon
                name={isExpanded ? "chevronDown" : "chevronRight"}
                size={15}
              />
            </Button>
          )}
        </div>
      </div>

      {isExpanded && showDetailHeaders && (
        <ReaderDetailHeaders
          senderName={msg.senderName}
          senderEmail={msg.senderEmail}
          to={msg.recipients}
          cc={msg.cc}
          bcc={effectiveBcc}
          showSenderAndSecurity
        />
      )}

      {isExpanded && (
        <div className="thread-body">
          {msg.bodyHtml ? (
            <SafeMailHtmlView
              html={msg.bodyHtml}
              theme={theme}
              htmlThemeMode={htmlThemeMode}
              translation={translation}
              onMailto={onMailto}
              onExternalLink={onExternalLink}
              onOpenImage={onOpenImage}
              onRetryInlineCid={onRetryInlineCid}
            />
          ) : (
            <PlainTextBody
              paragraphs={paragraphs}
              localizeText={localizeText}
              translation={translation}
              onExternalLink={onExternalLink}
              onMailto={onMailto}
            />
          )}
        </div>
      )}
    </article>
  );
}
