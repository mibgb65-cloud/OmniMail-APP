import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";

export function StorageImportCard({ accountId }: { accountId?: string }) {
  const { workspace } = useApp();
  const { t } = useI18n();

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
        {accountId
          ? t("mailImport.entryAccountCardBtn")
          : t("mailImport.entryCardBtn")}
      </Button>
    </div>
  );
}
