import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarImportChip() {
  const { workspace, mailImportStore } = useApp();
  const { t } = useI18n();
  if (!mailImportStore?.isActive) return null;
  const { job } = mailImportStore;

  return (
    <Tooltip label={t("mailImport.topbarChipTooltip")}>
      <Button
        variant="plain"
        className="topbar-import-chip topbar-pill"
        aria-label={t("mailImport.topbarChipRunning", {
          imported: job.importedCount,
        })}
        onClick={() =>
          workspace.setOverlay({
            type: "mail-import",
            accountId: job.accountId || undefined,
          })
        }
      >
        <Icon name="upload" size={13} />
        <span>
          {t("mailImport.topbarChipRunning", { imported: job.importedCount })}
        </span>
      </Button>
    </Tooltip>
  );
}
