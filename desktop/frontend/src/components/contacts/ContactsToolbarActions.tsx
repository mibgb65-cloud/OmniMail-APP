import { useGroupActions } from "./groups/useGroupActions";
import { canBackUp } from "../../services/contactBackup";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { contactApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";

export function ContactsToolbarActions({
  group,
  groupCount,
  onReview,
}: {
  group: string | null;
  groupCount: number;
  onReview: () => void;
}) {
  const { toastStore, workspace } = useApp();
  const { busy, importCards } = useGroupActions();
  const { t } = useI18n();

  const handleExportVCard = () => {
    void contactApi
      .exportVCard([])
      .then((savedPath) => {
        if (savedPath) {
          toastStore.pushToast({
            tone: "success",
            title: t("toasts.exportedVCard"),
            detail: savedPath,
          });
        }
      })
      .catch((err) =>
        toastStore.pushToast({
          tone: "danger",
          title: t("toasts.exportVCardFailed"),
          detail: parseBackendError(err).message,
        }),
      );
  };

  const importLabel = group
    ? t("contacts.importToGroup")
    : t("contacts.importVCard");
  const exportLabel = t("contacts.exportBtn");
  const reviewLabel = t("contacts.reviewDuplicates");

  return (
    <div className="contacts-toolbar-actions">
      <Button
        variant="secondary"
        size="sm"
        aria-label={importLabel}
        title={importLabel}
        disabled={busy}
        onClick={() => void importCards(group ?? "")}
      >
        <Icon name="upload" size={14} /> <span>{importLabel}</span>
      </Button>
      <Button
        variant="secondary"
        size="sm"
        aria-label={exportLabel}
        title={exportLabel}
        onClick={handleExportVCard}
      >
        <Icon name="download" size={14} /> <span>{exportLabel}</span>
      </Button>
      {workspace.isDesktop && workspace.accounts.some(canBackUp) && (
        <Button
          variant="secondary"
          size="sm"
          aria-label={t("enterprise.cloud")}
          title={t("enterprise.cloud")}
          onClick={() => workspace.setOverlay({ type: "contact-backup" })}
        >
          <Icon name="server" size={14} /> <span>{t("enterprise.cloud")}</span>
        </Button>
      )}
      <Button
        variant="secondary"
        size="sm"
        className="contacts-review-trigger"
        data-has-duplicates={groupCount > 0}
        aria-label={
          groupCount
            ? t("contacts.reviewDuplicatesCountAria", { count: groupCount })
            : reviewLabel
        }
        title={reviewLabel}
        onClick={onReview}
      >
        <Icon name="users" size={14} /> <span>{reviewLabel}</span>
        {groupCount > 0 && (
          <strong className="contacts-dup-count">{groupCount}</strong>
        )}
      </Button>
    </div>
  );
}
