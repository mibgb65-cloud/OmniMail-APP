import { useI18n } from "../../../../i18n";
import { importCount } from "../../../../state/mailImportResult";
import {
  isMailImportActive,
  type MailImportSourceResult,
} from "../../../../types/mailImport";
import { Icon } from "../../../common/Icon";
import { ClientMark, useClientLabel } from "./ClientMark";

export function attention(row: MailImportSourceResult) {
  return Boolean(
    row.failed ||
    row.incomplete ||
    row.missingBody ||
    row.unavailable ||
    row.recoveryInterrupted,
  );
}

export function ResultRow({
  row,
  destination,
  cancelled,
}: {
  row: MailImportSourceResult;
  destination?: string;
  cancelled: boolean;
}) {
  const { t } = useI18n();
  const label = useClientLabel()(row.client);
  const waiting = row.status === "idle";
  const working = isMailImportActive(row.status);
  const status = working
    ? "running"
    : row.status === "failed"
      ? "failed"
      : attention(row)
        ? "warning"
        : row.status;
  const name =
    destination &&
    row.name.replace(/\.(pst|ost|fox|box)$/i, "").toLowerCase() ===
      destination.toLowerCase()
      ? destination
      : row.name;
  const showDestination =
    destination && destination.toLowerCase() !== name.toLowerCase();
  const onlyRestored =
    !row.imported && !!row.recovered && row.recovered === row.updated;
  const skippedOnly =
    !working &&
    !row.updated &&
    !row.imported &&
    !!row.skipped &&
    attention(row);
  function resultLabel() {
    if (waiting)
      return t(cancelled ? "mailImport.notStarted" : "mailImport.waiting");
    if (row.imported)
      return t("mailImport.resultCount", { count: importCount(row.imported) });
    if (onlyRestored && row.recovered)
      return t("mailImport.recovered", { count: importCount(row.recovered) });
    if (row.updated)
      return t("mailImport.mailUpdated", { count: importCount(row.updated) });
    if (working) return t("mailImport.importing");
    if (row.status === "cancelled") return t("mailImport.stopped");
    if (skippedOnly)
      return t("mailImport.skippedMail", { count: importCount(row.skipped) });
    if (row.skipped) return t("mailImport.allExisting");
    return t(
      attention(row) || row.status === "failed"
        ? "mailImport.notImported"
        : "mailImport.noMail",
    );
  }
  const issues = [
    row.recoveryInterrupted && t("mailImport.recoveryInterrupted"),
    row.missingBody &&
      t("mailImport.bodyMissing", { count: importCount(row.missingBody) }),
    row.unavailable &&
      t("mailImport.notRead", { count: importCount(row.unavailable) }),
    row.incomplete &&
      t("mailImport.attachmentMissing", { count: importCount(row.incomplete) }),
    row.failed &&
      t("mailImport.failedImport", { count: importCount(row.failed) }),
  ]
    .filter(Boolean)
    .join(" · ");
  return (
    <div className="client-result" data-status={status}>
      <ClientMark client={row.client} />
      <div className="client-info">
        <strong className="truncate">{label}</strong>
        <span className="truncate" title={name}>
          {name}
        </span>
        {showDestination && (
          <span className="truncate" title={destination}>
            {t("mailImport.toMailbox", { name: destination })}
          </span>
        )}
      </div>
      <div className="client-counts">
        <span>{resultLabel()}</span>
        {!!row.imported && !!row.updated && (
          <small>
            {t("mailImport.mailUpdated", { count: importCount(row.updated) })}
          </small>
        )}
        {!!row.skipped && !skippedOnly && (
          <small>
            {t("mailImport.skippedMail", { count: importCount(row.skipped) })}
          </small>
        )}
      </div>
      <Icon
        name={
          waiting
            ? "clock"
            : working
              ? "refresh"
              : row.status === "cancelled"
                ? "square"
                : attention(row) || status === "failed"
                  ? "alertCircle"
                  : "checkCircle"
        }
        size={16}
      />
      {!!row.recovered && !onlyRestored && (
        <p className="client-restored">
          <Icon name="checkCircle" size={13} />
          {t("mailImport.recovered", { count: importCount(row.recovered) })}
        </p>
      )}
      {issues && !working && <p className="client-issues">{issues}</p>}
    </div>
  );
}
