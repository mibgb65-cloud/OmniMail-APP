import { useState } from "react";
import { useI18n } from "../../../../i18n";
import { useApp } from "../../../../state/AppContext";
import { clientSummary, importCount } from "../../../../state/mailImportResult";
import {
  computeMailImportPercent,
  isMailImportActive,
  type MailImportJobState,
} from "../../../../types/mailImport";
import { Button } from "../../../ui/button";
import { Icon } from "../../../common/Icon";
import { ResultRow, attention } from "./ClientResultRow";
import "./client-progress.css";

export function ClientProgress({
  job,
  onExportFailures,
}: {
  job: MailImportJobState;
  onExportFailures: () => void;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const accounts = new Map(
    workspace.accounts.map((account) => [account.id, account]),
  );
  const [visible, setVisible] = useState(40);
  const sources = job.sources ?? [];
  const active = isMailImportActive(job.status);
  const stopped = job.status === "cancelled";
  const total = job.recoveryTotal ?? 0;
  const recovering = active && total > 0;
  const done = Math.min(job.recoveryDone ?? 0, total);
  const pct = recovering
    ? Math.floor((100 * done) / total)
    : computeMailImportPercent(job);
  const summary = clientSummary(job);
  const title = active
    ? t(recovering ? "mailImport.recovering" : "mailImport.statusRunning")
    : stopped
      ? t("mailImport.stopped")
      : summary.title;
  const rows =
    sources.length <= 40
      ? sources
      : [
          ...sources.filter((row) => isMailImportActive(row.status)),
          ...sources.filter(
            (row) => !isMailImportActive(row.status) && attention(row),
          ),
          ...sources.filter(
            (row) => !isMailImportActive(row.status) && !attention(row),
          ),
        ];
  return (
    <section className="client-report">
      <div
        role="status"
        className="client-summary"
        data-tone={active ? "info" : summary.tone}
      >
        <span className="client-summary-icon">
          <Icon
            name={
              active
                ? "download"
                : stopped
                  ? "square"
                  : summary.tone === "success"
                    ? "checkCircle"
                    : "alertCircle"
            }
            size={22}
          />
        </span>
        <div>
          <strong>{title}</strong>
          {recovering ? (
            <p>
              {t("mailImport.recoveryProgress", {
                done: importCount(done),
                total: importCount(total),
              })}
            </p>
          ) : active || stopped ? (
            <p>
              {job.updatedCount
                ? summary.title
                : t("mailImport.resultCount", {
                    count: importCount(job.importedCount),
                  })}
            </p>
          ) : (
            !!(job.importedCount || job.updatedCount) && (
              <p>{t("mailImport.appLocation")}</p>
            )
          )}
        </div>
        {active && <span>{pct}%</span>}
        {active && (
          <div
            className="mail-import-progress-track"
            role="progressbar"
            aria-label={title}
            aria-valuenow={pct}
            aria-valuemin={0}
            aria-valuemax={100}
          >
            <div
              className="mail-import-progress-fill"
              style={{ width: pct + "%" }}
            />
          </div>
        )}
      </div>
      <div className="client-results">
        {rows.slice(0, visible).map((row, i) => {
          const account = accounts.get(row.accountId);
          const destination =
            account?.protocol === "local"
              ? account.name
              : account?.email || row.archiveName;
          return (
            <ResultRow
              key={i}
              row={row}
              destination={destination}
              cancelled={stopped}
            />
          );
        })}
        {rows.length > visible && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setVisible((n) => n + 40)}
          >
            {t("mailImport.showMore", { count: rows.length - visible })}
          </Button>
        )}
      </div>
      {!active && !!job.textOnlyCount && (
        <p className="client-note">
          <Icon name="info" size={15} />
          {t("mailImport.textOnly", { count: importCount(job.textOnlyCount) })}
        </p>
      )}
      {!!job.excludedCount && (
        <p className="client-note">
          {t("mailImport.excluded", { count: importCount(job.excludedCount) })}
        </p>
      )}
      {!active && !!job.failures?.length && (
        <Button
          className="client-export"
          variant="secondary"
          size="sm"
          onClick={onExportFailures}
        >
          <Icon name="download" size={14} />
          {t("mailImport.exportFailuresBtn")}
        </Button>
      )}
    </section>
  );
}
