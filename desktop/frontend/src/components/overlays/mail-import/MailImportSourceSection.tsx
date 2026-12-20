import { Button } from "../../ui/button";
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
  const singlePST =
    summary?.pstCount === 1 &&
    summary.totalFiles === 1 &&
    summary.rootPaths.length === 1 &&
    /\.pst$/i.test(summary.rootPaths[0]);

  return (
    <div className="settings-card mail-import-section">
      <div className="row-between">
        <strong style={{ fontSize: 13 }}>
          {t("mailImport.sourceSectionTitle")}
        </strong>
        {hasFiles && (
          <Button
            variant="ghost"
            size="sm"
            disabled={scanning}
            onClick={onClear}
          >
            {t("mailImport.clearSourceBtn")}
          </Button>
        )}
      </div>

      <div className="mail-import-actions">
        <Button
          variant="secondary"
          size="sm"
          disabled={scanning}
          onClick={onPickDirectory}
        >
          <Icon name="folder" size={14} />
          {scanning
            ? t("mailImport.scanningBtn")
            : t("mailImport.pickDirectoryBtn")}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          disabled={scanning}
          onClick={onPickFiles}
        >
          <Icon name="file" size={14} />
          {t("mailImport.pickFilesBtn")}
        </Button>
      </div>

      {hasFiles && summary ? (
        <div className="mail-import-summary-box">
          {singlePST ? (
            <div className="row-between">
              <strong className="truncate" title={summary.rootPaths[0]}>
                {summary.rootPaths[0].split(/[\\/]/).at(-1)}
              </strong>
              <span className="text-xs text-muted">
                {formatBytes(summary.totalBytes)}
              </span>
            </div>
          ) : (
            <>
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
                  pst: summary.pstCount,
                })}
              </div>
              {summary.pstCount > 0 && (
                <div
                  className="text-xs truncate"
                  title={summary.rootPaths.join("\n")}
                >
                  {summary.rootPaths
                    .map((path) => path.split(/[\\/]/).at(-1))
                    .join(" · ")}
                </div>
              )}
            </>
          )}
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
