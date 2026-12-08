import { useI18n } from "../../../i18n";
import { formatBytes } from "../../../state/storageHelpers";
import type { MailImportScanSummary } from "../../../types/mailImport";
import { Icon } from "../../common/Icon";

export function MailImportSourceSection({
  summary,
  scanning,
  onPickFiles,
  onPickDirectory,
  onClear,
}: {
  summary: MailImportScanSummary | null;
  scanning: boolean;
  onPickFiles: () => void;
  onPickDirectory: () => void;
  onClear: () => void;
}) {
  const { t } = useI18n();
  const hasFiles = Boolean(summary && summary.totalFiles > 0);

  return (
    <div className="settings-card mail-import-section">
      <div className="row-between">
        <strong style={{ fontSize: 13 }}>
          {t("mailImport.sourceSectionTitle")}
        </strong>
        {hasFiles && (
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            disabled={scanning}
            onClick={onClear}
          >
            {t("mailImport.clearSourceBtn")}
          </button>
        )}
      </div>

      <div className="mail-import-actions">
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={scanning}
          onClick={onPickDirectory}
        >
          <Icon name="folder" size={14} />
          {scanning
            ? t("mailImport.scanningBtn")
            : t("mailImport.pickDirectoryBtn")}
        </button>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={scanning}
          onClick={onPickFiles}
        >
          <Icon name="file" size={14} />
          {t("mailImport.pickFilesBtn")}
        </button>
      </div>

      {hasFiles && summary ? (
        <div className="mail-import-summary-box">
          <div style={{ fontSize: 13, fontWeight: 600 }}>
            {t("mailImport.sourceSummaryTitle", {
              total: summary.totalFiles,
              size: formatBytes(summary.totalBytes),
            })}
          </div>
          <div className="text-xs text-muted">
            {t("mailImport.sourceSummaryBreakdown", {
              eml: summary.emlCount,
              mbox: summary.mboxCount,
            })}
          </div>
          {summary.subdirCount > 0 && (
            <div className="text-xs text-muted">
              {t("mailImport.sourceSubdirHint", {
                count: summary.subdirCount,
                sample: (summary.sampleSubdirs ?? []).join("、"),
              })}
            </div>
          )}
          {summary.unsupportedSkip > 0 && (
            <div className="text-xs text-muted">
              {t("mailImport.sourceSkippedHint", {
                count: summary.unsupportedSkip,
              })}
            </div>
          )}
        </div>
      ) : (
        <div className="text-xs text-muted">
          {t("mailImport.sourceEmptyHint")}
        </div>
      )}
    </div>
  );
}
