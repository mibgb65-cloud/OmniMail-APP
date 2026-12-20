import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { ProviderIcon } from "../common/ProviderIcon";

export function MuseAccountsSection() {
  const { workspace, museStore } = useApp();
  const { t } = useI18n();
  if (!museStore.status.bound || !museStore.status.verifiedEmail) return null;

  return (
    <div className="settings-card">
      <div className="settings-row">
        <div className="row settings-copy">
          <ProviderIcon provider="muse" size={26} />
          <div>
            <div className="settings-item-title">
              <strong className="settings-field-title">
                {museStore.status.accountName || t("muse.settingsCardTitle")}
              </strong>
              <Badge variant="accent">{t("muse.addModalCardBadge")}</Badge>
            </div>
            <div className="text-xs text-muted">
              {t("muse.settingsCardSub", {
                email: museStore.status.verifiedEmail,
              })}
            </div>
          </div>
        </div>
        <div className="settings-actions">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => {
              workspace.setOverlay({ type: "none" });
              workspace.setScreen("muse");
            }}
          >
            {t("muse.openViewBtn")}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => void museStore.disconnect()}
          >
            {t("muse.disconnectBtn")}
          </Button>
        </div>
      </div>
    </div>
  );
}
