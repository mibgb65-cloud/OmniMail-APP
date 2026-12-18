import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";

export function StorageImportCard({ accountId }: { accountId?: string }) {
  const { workspace } = useApp();
  const { t } = useI18n();

  return (
    <div className="settings-card">
      <div className="settings-row">
        <SettingDescription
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
          <Icon name="upload" size={14} />
          {accountId
            ? t("mailImport.entryAccountCardBtn")
            : t("mailImport.entryCardBtn")}
        </Button>
      </div>
    </div>
  );
}
