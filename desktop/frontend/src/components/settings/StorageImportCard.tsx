import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";

export function StorageImportCard({ accountId }: { accountId?: string }) {
  const { workspace, mailImportStore } = useApp();
  const { t } = useI18n();
  const hasResult = !!mailImportStore?.job?.finishedAtMs;

  return (
    <div
      className={
        accountId ? "settings-row settings-section-head" : "settings-row"
      }
    >
      <SettingDescription
        section={!!accountId}
        heading={t("mailImport.entryCardTitle")}
        desc={t("mailImport.entryCardDesc")}
      />
      <Button
        size="sm"
        onClick={() =>
          workspace.setOverlay({
            type: "mail-import",
            accountId,
          })
        }
      >
        <Icon
          name={mailImportStore?.isActive ? "clock" : "download"}
          size={14}
        />
        {mailImportStore?.isActive
          ? t(
              mailImportStore.job.syncOnly
                ? "mailImport.syncProgress"
                : "mailImport.progressTitle",
            )
          : hasResult
            ? t("mailImport.viewResult")
            : accountId
              ? t("mailImport.entryAccountCardBtn")
              : t("mailImport.entryCardBtn")}
      </Button>
    </div>
  );
}
