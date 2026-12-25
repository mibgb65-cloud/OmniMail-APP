import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";

export function SenderGroupBack() {
  const { mailStore } = useApp();
  const { t } = useI18n();
  const sender = mailStore.senderGroups?.focus;
  if (!sender) return null;
  const label = [sender.name, sender.email].filter(Boolean).join(" · ");
  return (
    <Button
      variant="plain"
      className="sender-group-back"
      onClick={() => {
        mailStore.clearChecked();
        mailStore.senderGroups.close();
      }}
      title={label}
    >
      <span className="sender-group-back-icon" aria-hidden="true">
        <Icon name="arrowLeft" size={17} />
      </span>
      <span className="sender-group-back-copy">
        <span className="sender-group-back-label">
          {t("folders.groupBack")}
        </span>
        <span className="sender-group-back-contact truncate">{label}</span>
      </span>
    </Button>
  );
}
