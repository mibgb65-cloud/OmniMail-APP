import { useI18n, type TranslationKey } from "../../../i18n";
import {
  computeMailImportPercent,
  type MailImportJobState,
  type MailImportStatus,
} from "../../../types/mailImport";
import { Icon } from "../../common/Icon";

const STATUS_LABEL_KEY: Record<MailImportStatus, TranslationKey> = {
  idle: "mailImport.statusScanning",
  scanning: "mailImport.statusScanning",
  running: "mailImport.statusRunning",
  completed: "mailImport.statusCompleted",
  cancelled: "mailImport.statusCancelled",
  failed: "mailImport.statusFailed",
};

export function MailImportProgressSection({
  job,
  onExportFailures,
}: {
  job: MailImportJobState;
  onExportFailures: () => void;
}) {
  const { t } = useI18n();
  const pct = computeMailImportPercent(job);
  const failures = job.failures ?? [];

  return (
    <div className="settings-card mail-import-section">
      <div className="row-between">
        <strong style={{ fontSize: 14 }}>
          {t(STATUS_LABEL_KEY[job.status])}
        </strong>
        <span className="text-xs text-muted">{pct}%</span>
      </div>

      <div
        className="mail-import-progress-track"
        role="progressbar"
        aria-valuenow={pct}
        aria-valuemin={0}
        aria-valuemax={100}
      >
        <div
          className="mail-import-progress-fill"
          data-status={job.status}
          style={{ width: `${pct}%` }}
        />
      </div>

      {job.currentSource && (
        <div className="text-xs text-muted truncate">
          {t("mailImport.currentSourceLabel", { source: job.currentSource })}
        </div>
      )}

      {job.errorMessage && (
        <div className="text-xs" style={{ color: "var(--status-danger)" }}>
          {job.errorMessage}
        </div>
      )}

      <div className="mail-import-stats-grid">
        <div className="mail-import-stat-card">
          <span className="text-xs text-muted">
            {t("mailImport.statImported")}
          </span>
          <span className="mail-import-stat-value">{job.importedCount}</span>
        </div>
        <div className="mail-import-stat-card">
          <span className="text-xs text-muted">
            {t("mailImport.statSkipped")}
          </span>
          <span className="mail-import-stat-value">{job.skippedDuplicate}</span>
        </div>
        <div className="mail-import-stat-card">
          <span className="text-xs text-muted">
            {t("mailImport.statFailed")}
          </span>
          <span className="mail-import-stat-value">{job.failedCount}</span>
        </div>
        <div className="mail-import-stat-card">
          <span className="text-xs text-muted">
            {t("mailImport.statFiles")}
          </span>
          <span className="mail-import-stat-value">
            {job.processedFiles}/{job.totalFiles}
          </span>
        </div>
      </div>

      {failures.length > 0 && (
        <div className="mail-import-section">
          <div className="row-between">
            <span className="text-xs text-muted">
              {t("mailImport.failuresTitle", {
                total: job.failedCount,
                shown: failures.length,
              })}
            </span>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={onExportFailures}
            >
              <Icon name="download" size={13} />
              {t("mailImport.exportFailuresBtn")}
            </button>
          </div>
          <div className="mail-import-failures">
            {failures.map((item, idx) => (
              <div
                key={`${item.source}-${idx}`}
                className="mail-import-failure-row"
              >
                <strong className="truncate">{item.source}</strong>
                <span className="text-muted">{item.reason}</span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
