import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";

export function RemoveAccountCard({ onRemove }: { onRemove: () => void }) {
  const { t } = useI18n();
  return (
    <div className="settings-card">
      <h3 className="settings-section-title">
        {t("settings.accountManageHeading")}
      </h3>
      <div className="settings-row settings-danger">
        <SettingDescription
          heading={t("settings.removeAccountTitle")}
          desc={t("settings.removeAccountDesc")}
        />
        <Button variant="destructive" size="sm" onClick={onRemove}>
          {t("settings.removeAccountBtn")}
        </Button>
      </div>
    </div>
  );
}
