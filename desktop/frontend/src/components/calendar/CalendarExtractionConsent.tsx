import { useI18n } from "../../i18n";
import { ModalShell } from "../common/ModalShell";

export function CalendarExtractionConsent({
  onClose,
  onConfirm,
}: {
  onClose: () => void;
  onConfirm: () => void;
}) {
  const { t } = useI18n();
  return (
    <ModalShell
      heading={t("calendar.extract")}
      onClose={onClose}
      footer={
        <button type="button" className="btn btn-primary" onClick={onConfirm}>
          {t("calendar.consentContinue")}
        </button>
      }
    >
      <p>{t("calendar.consent")}</p>
    </ModalShell>
  );
}
