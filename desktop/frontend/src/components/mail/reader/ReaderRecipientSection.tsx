import { Button } from "../../ui/button";
import { useMemo, type MouseEvent } from "react";
import { useI18n } from "../../../i18n";
import {
  formatRecipientSummaryText,
  parseRecipientList,
} from "../../../utils/recipientList";
import { Icon } from "../../common/Icon";

export function ReaderRecipientSummaryRow({
  to,
  cc,
  bcc,
  suffixText,
  canExpand,
  alwaysAllowDetailToggle = false,
  expanded,
  onToggle,
}: {
  to?: string | readonly string[] | null;
  cc?: string | readonly string[] | null;
  bcc?: string | readonly string[] | null;
  suffixText?: string;
  canExpand: boolean;
  alwaysAllowDetailToggle?: boolean;
  expanded: boolean;
  onToggle: () => void;
}) {
  const { t } = useI18n();
  const toList = useMemo(() => parseRecipientList(to), [to]);
  const ccList = useMemo(() => parseRecipientList(cc), [cc]);
  const bccList = useMemo(() => parseRecipientList(bcc), [bcc]);

  const totalCount = toList.length + ccList.length + bccList.length;
  const extraCount = Math.max(0, totalCount - 1);

  const toText = formatRecipientSummaryText(to);
  const ccText = formatRecipientSummaryText(cc);
  const bccText = formatRecipientSummaryText(bcc);

  const baseLine = toText
    ? t("reader.recipientsPrefix", { to: toText })
    : ccText
      ? t("reader.ccPrefix", { cc: ccText })
      : bccText
        ? t("reader.bccPrefix", { bcc: bccText })
        : t("reader.recipientsPrefix", { to: "—" });
  const summaryLine = suffixText ? `${baseLine} · ${suffixText}` : baseLine;
  const showToggle =
    alwaysAllowDetailToggle || extraCount > 0 || summaryLine.length > 36;

  const handleToggle = (e: MouseEvent) => {
    e.stopPropagation();
    onToggle();
  };

  return (
    <div className="reader-recipient-summary-row">
      <span
        title={summaryLine}
        className={`truncate reader-recipient-summary-text${canExpand && showToggle ? " is-interactive" : ""}`}
        onClick={canExpand && showToggle ? handleToggle : undefined}
      >
        {summaryLine}
      </span>

      {!canExpand && extraCount > 0 && (
        <span className="reader-recipient-count-pill">
          {t("reader.recipientCountBadge", { count: extraCount })}
        </span>
      )}

      {canExpand && showToggle && (
        <Button
          variant="plain"
          className={`reader-recipient-toggle${extraCount > 0 && !expanded ? " has-count" : ""}`}
          aria-expanded={expanded}
          onClick={handleToggle}
        >
          <span>
            {expanded
              ? t(
                  alwaysAllowDetailToggle
                    ? "reader.hideDetails"
                    : "reader.collapseRecipients",
                )
              : extraCount > 0
                ? t("reader.expandRecipientsCount", { count: extraCount })
                : t("reader.showDetails")}
          </span>
          {(expanded || extraCount > 0) && (
            <Icon name={expanded ? "chevronUp" : "chevronDown"} size={12} />
          )}
        </Button>
      )}
    </div>
  );
}
