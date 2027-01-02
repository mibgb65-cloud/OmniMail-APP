import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { importCount } from "../../state/mailImportResult";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarImportChip() {
  const { workspace, mailImportStore } = useApp();
  const { t } = useI18n();
  if (!mailImportStore?.isActive) return null;
  const { job } = mailImportStore;
  const label = job.recoveryTotal
    ? t("mailImport.checkingOriginals", {
        done: importCount(job.recoveryDone ?? 0),
        total: importCount(job.recoveryTotal),
      })
    : job.syncOnly
      ? t("mailImport.syncSaved", {
          count: job.uploadedCount + job.alreadyRemote,
        })
      : t("mailImport.topbarChipRunning", { imported: job.importedCount });

  return (
    <Tooltip
      label={t(
        job.syncOnly
          ? "mailImport.syncProgress"
          : "mailImport.topbarChipTooltip",
      )}
    >
      <Button
        variant="plain"
        className="topbar-import-chip topbar-pill"
        aria-label={label}
        onClick={() =>
          workspace.setOverlay({
            type: "mail-import",
            accountId: job.sources?.length
              ? undefined
              : job.accountId || undefined,
          })
        }
      >
        <Icon name={job.syncOnly ? "upload" : "download"} size={13} />
        <span>{label}</span>
      </Button>
    </Tooltip>
  );
}
