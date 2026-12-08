import { useI18n } from "../../../i18n";

export function MailImportFooter({
  showProgress,
  active,
  canStart,
  onStart,
  onBackground,
  onStop,
  onNewImport,
  onDone,
}: {
  showProgress: boolean;
  active: boolean;
  canStart: boolean;
  onStart: () => void;
  onBackground: () => void;
  onStop: () => void;
  onNewImport: () => void;
  onDone: () => void;
}) {
  const { t } = useI18n();
  if (!showProgress) {
    return (
      <>
        <span className="text-xs text-muted">
          {t("mailImport.footerIdleHint")}
        </span>
        <button
          type="button"
          className="btn btn-primary"
          disabled={!canStart}
          onClick={onStart}
        >
          {t("mailImport.startBtn")}
        </button>
      </>
    );
  }
  if (active) {
    return (
      <>
        <button
          type="button"
          className="btn btn-secondary"
          onClick={onBackground}
        >
          {t("mailImport.backgroundBtn")}
        </button>
        <button type="button" className="btn btn-danger" onClick={onStop}>
          {t("mailImport.stopBtn")}
        </button>
      </>
    );
  }
  return (
    <>
      <button type="button" className="btn btn-secondary" onClick={onNewImport}>
        {t("mailImport.newImportBtn")}
      </button>
      <button type="button" className="btn btn-primary" onClick={onDone}>
        {t("mailImport.closeBtn")}
      </button>
    </>
  );
}
