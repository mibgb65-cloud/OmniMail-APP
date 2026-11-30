import { useI18n } from "../../i18n";

export function RemoveAccountCard({ onRemove }: { onRemove: () => void }) {
  const { t } = useI18n();
  return (
    <div className="settings-card">
      <div className="row-between">
        <div>
          <strong style={{ fontSize: 13, color: "var(--status-danger)" }}>
            {t("settings.removeAccountTitle")}
          </strong>
          <div className="text-xs text-muted">
            {t("settings.removeAccountDesc")}
          </div>
        </div>
        <button
          type="button"
          className="btn btn-danger btn-sm"
          onClick={onRemove}
        >
          {t("settings.removeAccountBtn")}
        </button>
      </div>
    </div>
  );
}
