import { useState } from "react";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { ModalShell } from "../common/ModalShell";
import { CalendarEventFields } from "./CalendarEventFields";

export function CalendarNoteModal({
  note,
  accountId,
  onChange,
  onClose,
}: {
  note?: ComposeCalendarInput;
  accountId?: string;
  onChange: (next?: ComposeCalendarInput) => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const [saving, setSaving] = useState(false);

  if (!note) return null;

  const save = () => {
    if (!accountId) return;
    setSaving(true);
    void MailService.SaveCalendarNote(accountId, "", note)
      .then(() => onClose())
      .catch((error) =>
        toastStore.pushToast({
          tone: "danger",
          title: t("calendar.failed"),
          detail: parseBackendError(error).message,
        }),
      )
      .finally(() => setSaving(false));
  };

  return (
    <ModalShell
      heading={t("calendar.newNote")}
      onClose={() => {
        if (!saving) onClose();
      }}
      footer={
        <>
          <button
            type="button"
            className="btn btn-secondary"
            disabled={saving}
            onClick={onClose}
          >
            {t("common.cancel")}
          </button>
          <button
            type="button"
            className="btn btn-primary"
            disabled={
              saving ||
              !note.title?.trim() ||
              !note.startAtMs ||
              note.endAtMs <= note.startAtMs
            }
            onClick={save}
          >
            {t("calendar.save")}
          </button>
        </>
      }
    >
      <CalendarEventFields event={note} onChange={onChange} />
    </ModalShell>
  );
}
