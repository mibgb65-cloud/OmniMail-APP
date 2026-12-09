import { useState } from "react";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import {
  AsyncActionButton,
  type AsyncActionStatus,
} from "../common/AsyncActionButton";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { PortalModalLayer } from "../common/PortalModalLayer";
import { CalendarEventFields } from "./CalendarEventFields";
import { useCalendarConflictCheck } from "./useCalendarConflictCheck";

export function CalendarNoteModal({
  note,
  accountId,
  onChange,
  onClose,
  onSaved,
  onSwitchToInvite,
}: {
  note?: ComposeCalendarInput;
  accountId?: string;
  onChange: (next?: ComposeCalendarInput) => void;
  onClose: () => void;
  onSaved?: (saved: ComposeCalendarInput) => void;
  onSwitchToInvite?: (draft: ComposeCalendarInput) => void;
}) {
  const { t } = useI18n();
  const { toastStore, composeStore } = useApp();
  const [status, setStatus] = useState<AsyncActionStatus>("idle");
  const [wasOpen, setWasOpen] = useState(Boolean(note));
  if (Boolean(note) !== wasOpen) {
    setWasOpen(Boolean(note));
    if (status !== "idle") setStatus("idle");
  }
  const conflict = useCalendarConflictCheck(note);
  const busy = status === "loading" || status === "success";
  const dismiss = () => {
    setStatus("idle");
    onClose();
  };

  const save = (current: ComposeCalendarInput) => {
    const cleanTitle = current.title?.trim() ?? "";
    if (!accountId || !cleanTitle || current.endAtMs <= current.startAtMs)
      return;
    setStatus("loading");
    const payload = { ...current, title: cleanTitle };
    void MailService.SaveCalendarNote(accountId, "", payload)
      .then(() => {
        setStatus("success");
        onSaved?.(payload);
        toastStore.pushToast({
          tone: "success",
          title: t("calendar.savedNoteToast", { title: cleanTitle }),
        });
      })
      .catch((error) => {
        setStatus("error");
        toastStore.pushToast({
          tone: "danger",
          title: t("calendar.failed"),
          detail: parseBackendError(error).message,
        });
      });
  };

  return (
    <PortalModalLayer
      value={note ?? null}
      closeDisabled={busy}
      onClose={dismiss}
    >
      {(current) => {
        const hasTitle = Boolean(current.title?.trim());
        const invalidRange =
          !current.startAtMs || current.endAtMs <= current.startAtMs;
        const statusTone = invalidRange
          ? "danger"
          : conflict
            ? "conflict"
            : hasTitle && conflict === false
              ? "free"
              : "muted";
        const statusText = invalidRange
          ? t("calendar.invalidTime")
          : !hasTitle
            ? t("calendar.titleRequiredHint")
            : conflict
              ? t("calendar.conflictSaveHint")
              : t("calendar.free");

        return (
          <ModalShell
            heading={t("calendar.newNote")}
            subtitle={t("calendar.newNoteSub")}
            badge={
              <span className="cal-note-layer-badge">
                <span className="cal-note-layer-dot" aria-hidden="true" />
                <span>{t("calendar.manualSource")}</span>
              </span>
            }
            headerRight={
              Boolean(accountId || onSwitchToInvite) && (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm cal-switch-invite-btn"
                  disabled={busy}
                  onClick={() => {
                    dismiss();
                    if (onSwitchToInvite) {
                      onSwitchToInvite(current);
                    } else {
                      void composeStore.openPrefilledCompose({
                        subject: current.title?.trim() ?? "",
                        body: current.description?.trim() ?? "",
                        calendarInvite: { ...current, enabled: true },
                      });
                    }
                  }}
                >
                  <Icon name="send" size={13} />
                  <span>{t("calendar.switchToInvite")}</span>
                </button>
              )
            }
            maxWidth={560}
            cardClassName="cal-note-modal-card"
            onClose={() => {
              if (!busy) dismiss();
            }}
            footer={
              <>
                <span
                  className="cal-modal-footer-status"
                  data-tone={statusTone}
                  aria-live="polite"
                >
                  <Icon
                    name={
                      statusTone === "danger" || statusTone === "conflict"
                        ? "alertCircle"
                        : statusTone === "free"
                          ? "checkCircle"
                          : "calendar"
                    }
                    size={14}
                  />
                  <span className="truncate">{statusText}</span>
                </span>
                <div className="row">
                  <button
                    type="button"
                    className="btn btn-secondary"
                    disabled={busy}
                    onClick={dismiss}
                  >
                    {t("common.cancel")}
                  </button>
                  <AsyncActionButton
                    status={status}
                    disabled={!accountId || !hasTitle || invalidRange}
                    idleIcon="plus"
                    idleLabel={
                      conflict ? t("calendar.saveAnyway") : t("calendar.save")
                    }
                    loadingLabel={t("calendar.saving")}
                    successLabel={t("calendar.saveSuccess")}
                    successHoldMs={420}
                    onSuccessHoldEnd={dismiss}
                    onClick={() => save(current)}
                  />
                </div>
              </>
            }
          >
            <CalendarEventFields
              event={current}
              autoFocusTitle
              onSubmitTitle={() => save(current)}
              onChange={(next) => {
                if (status === "error") setStatus("idle");
                onChange(next);
              }}
            />
          </ModalShell>
        );
      }}
    </PortalModalLayer>
  );
}
