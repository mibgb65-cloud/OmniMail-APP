import { useState } from "react";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Checkbox } from "../common/Checkbox";
import { ModalShell } from "../common/ModalShell";
import { CalendarRsvpButtons } from "./CalendarRsvpButtons";
import { CalendarEventFields } from "./CalendarEventFields";
import { CalendarMiniMonth } from "./CalendarMiniMonth";
import { eventTime, newInvite } from "./calendarDates";
import { eventKey, type CalendarEvent } from "./calendarEvents";

export function CalendarSidebar({
  day,
  onDay,
  items,
  visible,
  hidden,
  onHidden,
  onSelect,
}: {
  day: Date;
  onDay: (day: Date) => void;
  items: CalendarEvent[];
  visible: CalendarEvent[];
  hidden: string[];
  onHidden: (next: string[]) => void;
  onSelect: (key: string) => void;
}) {
  const { workspace, composeStore, toastStore } = useApp();
  const { t, lang } = useI18n();
  const [note, setNote] = useState<ComposeCalendarInput>();
  const [saving, setSaving] = useState(false);
  const localAccount =
    workspace.accounts.find(
      (a) => a.id === workspace.settings.defaultSendAccountId,
    )?.id ?? workspace.accounts[0]?.id;
  const pending = visible.filter(
    (ev) => ev.rsvp === "pending" && ev.method === "REQUEST" && ev.messageId,
  );
  const sources = [
    ...workspace.accounts.map((a) => ({ id: a.id, label: a.name || a.email })),
    { id: "ai_extracted", label: t("calendar.aiSource") },
    { id: "manual", label: t("calendar.manualSource") },
  ];
  const sourceFor = (event: CalendarEvent) =>
    event.source === "ai_extracted" || event.source === "manual"
      ? event.source
      : event.accountId;
  const save = () => {
    if (!note || !localAccount) return;
    setSaving(true);
    void MailService.SaveCalendarNote(localAccount, "", note)
      .then(() => setNote(undefined))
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
    <aside className="panel-card cal-side">
      <CalendarMiniMonth day={day} onPick={onDay} />
      <div className="cal-row cal-create">
        <button
          type="button"
          className="btn btn-primary btn-sm"
          onClick={() =>
            composeStore.openNewCompose(undefined, undefined, newInvite(day))
          }
        >
          <Icon name="calendar" size={14} /> {t("calendar.newEvent")}
        </button>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          aria-label={t("calendar.newNote")}
          title={t("calendar.newNote")}
          disabled={!localAccount}
          onClick={() => setNote(newInvite(day))}
        >
          +
        </button>
      </div>
      <div className="cal-row cal-subhead">
        <strong>{t("calendar.layers")}</strong>
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={() => onHidden([])}
        >
          {t("calendar.allSources")}
        </button>
      </div>
      {sources.map(({ id, label }) => (
        <div className="cal-source" key={id}>
          <Checkbox
            size="sm"
            ariaLabel={label}
            checked={!hidden.includes(id)}
            onChange={() =>
              onHidden(
                hidden.includes(id)
                  ? hidden.filter((x) => x !== id)
                  : [...hidden, id],
              )
            }
          />
          <span>{label}</span>
          <small>{items.filter((ev) => sourceFor(ev) === id).length}</small>
        </div>
      ))}
      <h3 className="cal-subhead">
        {t("calendar.pendingQueue")}{" "}
        <span className="pill pill-warning">{pending.length}</span>
      </h3>
      {pending.length === 0 && (
        <p className="text-xs text-muted">{t("calendar.noPending")}</p>
      )}
      {pending.map((ev) => (
        <article
          key={eventKey(ev)}
          className="cal-pending"
          data-status={ev.conflict ? "conflict" : "pending"}
        >
          <button
            type="button"
            className="cal-event-link"
            onClick={() => onSelect(eventKey(ev))}
          >
            {ev.title}
          </button>
          <small>
            {eventTime(ev.startAtMs, ev.endAtMs, ev.isAllDay, lang)}
          </small>
          <CalendarRsvpButtons event={ev} />
        </article>
      ))}
      {note && (
        <ModalShell
          heading={t("calendar.newNote")}
          onClose={() => {
            if (!saving) setNote(undefined);
          }}
          footer={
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
          }
        >
          <CalendarEventFields event={note} onChange={setNote} />
        </ModalShell>
      )}
    </aside>
  );
}
