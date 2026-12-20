import { useMemo } from "react";
import { useI18n } from "../../../i18n";
import {
  parseRecipientList,
  type ParsedRecipient,
} from "../../../utils/recipientList";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";

function RecipientChip({ item }: { item: ParsedRecipient }) {
  if (item.name && item.email) {
    return (
      <span className="reader-recipient-chip">
        <span className="reader-recipient-name">{item.name}</span>
        <span className="reader-recipient-email">&lt;{item.email}&gt;</span>
      </span>
    );
  }
  if (item.email) {
    return (
      <span className="reader-recipient-chip">
        <span className="reader-recipient-email">{item.email}</span>
      </span>
    );
  }
  return (
    <span className="reader-recipient-chip">
      <span className="reader-recipient-name">{item.name || item.raw}</span>
    </span>
  );
}

function RecipientMetaRow({
  label,
  items,
  field,
}: {
  label: string;
  items: ParsedRecipient[];
  field: "from" | "to" | "cc" | "bcc";
}) {
  return (
    <div className="reader-header-meta-row" data-header-field={field}>
      <div className="reader-header-meta-label">
        <span>{label}</span>
        {items.length > 1 && (
          <span className="reader-header-meta-count">{items.length}</span>
        )}
      </div>
      <div className="reader-recipient-chip-list">
        {items.length > 0 ? (
          items.map((item, idx) => (
            <RecipientChip
              key={`${field}-${idx}-${item.email || item.raw}`}
              item={item}
            />
          ))
        ) : (
          <span className="reader-recipient-empty">—</span>
        )}
      </div>
    </div>
  );
}

export function ReaderDetailHeaders({
  senderName,
  senderEmail,
  to,
  cc,
  bcc,
  showSenderAndSecurity = false,
}: {
  senderName?: string;
  senderEmail?: string;
  to?: string | readonly string[] | null;
  cc?: string | readonly string[] | null;
  bcc?: string | readonly string[] | null;
  showSenderAndSecurity?: boolean;
}) {
  const { t } = useI18n();
  const toList = useMemo(() => parseRecipientList(to), [to]);
  const ccList = useMemo(() => parseRecipientList(cc), [cc]);
  const bccList = useMemo(() => parseRecipientList(bcc), [bcc]);
  const senderItems = useMemo<ParsedRecipient[]>(() => {
    if (!showSenderAndSecurity) return [];
    const cleanName = (senderName ?? "").trim();
    const cleanEmail = (senderEmail ?? "").trim();
    const distinctName =
      cleanName && cleanName.toLowerCase() !== cleanEmail.toLowerCase()
        ? cleanName
        : "";
    return [
      {
        name: distinctName,
        email: cleanEmail,
        raw:
          distinctName && cleanEmail
            ? `${distinctName} <${cleanEmail}>`
            : cleanEmail || cleanName,
      },
    ];
  }, [senderEmail, senderName, showSenderAndSecurity]);

  const showToRow =
    toList.length > 0 || (ccList.length === 0 && bccList.length === 0);

  return (
    <div
      className="thread-detail-headers reader-detail-headers-wrap"
      onClick={(e) => e.stopPropagation()}
    >
      <FadeScroll
        className="reader-detail-headers-scroll"
        surface="--bg-surface"
        label={t("reader.recipientsScrollAria")}
      >
        <div className="reader-detail-headers-grid">
          {showSenderAndSecurity && (
            <RecipientMetaRow
              label={t("reader.headerFromLabel")}
              items={senderItems}
              field="from"
            />
          )}
          {showToRow && (
            <RecipientMetaRow
              label={t("reader.headerToLabel")}
              items={toList}
              field="to"
            />
          )}
          {ccList.length > 0 && (
            <RecipientMetaRow
              label={t("reader.headerCcLabel")}
              items={ccList}
              field="cc"
            />
          )}
          {bccList.length > 0 && (
            <RecipientMetaRow
              label={t("reader.headerBccLabel")}
              items={bccList}
              field="bcc"
            />
          )}
          {showSenderAndSecurity && (
            <div
              className="reader-header-meta-row"
              data-header-field="security"
            >
              <div className="reader-header-meta-label">
                <span>{t("reader.headerSecurityLabel")}</span>
              </div>
              <div className="reader-security-meta-text">
                {t("reader.tlsVerifiedValue")}
              </div>
            </div>
          )}
        </div>
      </FadeScroll>
    </div>
  );
}
