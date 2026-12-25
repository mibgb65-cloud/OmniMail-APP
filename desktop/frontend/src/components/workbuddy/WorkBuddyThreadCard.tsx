import { SenderAvatar } from "../mail/SenderAvatar";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type {
  WorkBuddyAttachmentMeta,
  WorkBuddyMessageDetail,
} from "../../types/workbuddy";
import {
  formatAgentMailTime,
  parseMailAddressDisplay,
} from "../../utils/agentMailFormat";
import { ReaderDetailHeaders } from "../mail/reader/ReaderDetailHeaders";
import { ReaderRecipientSummaryRow } from "../mail/reader/ReaderRecipientSection";
import { SafeMailHtmlView } from "../mail/reader/SafeMailHtmlView";
import { useReaderLinkHandlers } from "../mail/reader/useReaderLinkHandlers";
import { WorkBuddyAttachmentList } from "./WorkBuddyReaderExtras";

export function WorkBuddyThreadCard({
  detail,
  savingAttachmentId,
  onSaveAttachment,
}: {
  detail: WorkBuddyMessageDetail;
  savingAttachmentId: string;
  onSaveAttachment: (att: WorkBuddyAttachmentMeta) => void;
}) {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const [showRecipients, setShowRecipients] = useState(false);
  const { onMailto, onExternalLink } = useReaderLinkHandlers(false);

  const senderParsed = parseMailAddressDisplay(detail.from);
  const senderName = senderParsed.name || senderParsed.email || "—";

  return (
    <article className="thread-card wb-thread-card">
      <div className="thread-card-head wb-thread-head">
        <div className="wb-thread-head-left">
          <SenderAvatar
            name={senderName}
            email={senderParsed.email}
            className="agent-reader-avatar"
          />
          <div style={{ minWidth: 0, flex: 1 }}>
            <div className="row" style={{ gap: 6, minWidth: 0 }}>
              <strong className="wb-sender-name truncate">{senderName}</strong>
              {senderParsed.email && (
                <span className="wb-sender-email truncate">
                  &lt;{senderParsed.email}&gt;
                </span>
              )}
            </div>
            <ReaderRecipientSummaryRow
              to={detail.to}
              cc={detail.cc}
              suffixText={t("workbuddy.fromWorkBuddySuffix")}
              canExpand
              expanded={showRecipients}
              onToggle={() => setShowRecipients((v) => !v)}
            />
          </div>
        </div>
        <span className="wb-detail-time">
          {formatAgentMailTime(detail.createdAt, lang, "detail")}
        </span>
      </div>

      {showRecipients && <ReaderDetailHeaders to={detail.to} cc={detail.cc} />}

      <div className="thread-body wb-thread-body">
        {detail.bodyFormat === "HTML" && detail.sanitizedHtml ? (
          <SafeMailHtmlView
            html={detail.sanitizedHtml}
            theme={workspace.settings.theme}
            htmlThemeMode={workspace.settings.darkHtmlMode}
            onMailto={onMailto}
            onExternalLink={onExternalLink}
          />
        ) : (
          <pre className="wb-plain-body">{detail.plainText}</pre>
        )}
        <WorkBuddyAttachmentList
          attachments={detail.attachments}
          savingAttachmentId={savingAttachmentId}
          onSaveAttachment={onSaveAttachment}
        />
      </div>
    </article>
  );
}
