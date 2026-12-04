import { useState } from "react";
import * as AiService from "../../../bindings/omnimail/services/aiservice";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { CalendarSuggestion } from "../../../bindings/omnimail/internal/ai/models";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import { Icon } from "../common/Icon";
import { CalendarExtractionConsent } from "./CalendarExtractionConsent";
import { CalendarEventFields } from "./CalendarEventFields";
import { browserZone, dayKey, eventTime } from "./calendarDates";
import { focusCalendarEvent } from "./calendarNavigation";
export function AiScheduleSuggestionCard({ mailId }: { mailId: string }) {
  const { workspace, toastStore } = useApp();
  const { lang, t } = useI18n();
  const [consent, setConsent] = useState(false);
  const [editing, setEditing] = useState(false);
  const [busy, setBusy] = useState(false);
  const [suggestion, setSuggestion] = useState<
    CalendarSuggestion | null | undefined
  >();
  if (!workspace.settings.aiEnabled || !isWailsDesktop()) return null;
  const error = (err: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: t("calendar.failed"),
      detail: parseBackendError(err).message,
    });
  const extract = () => {
    setConsent(false);
    setBusy(true);
    void AiService.ExtractCalendarSuggestion(mailId, browserZone(), true)
      .then(setSuggestion)
      .catch(error)
      .finally(() => setBusy(false));
  };
  const event = suggestion?.event;
  const save = () => {
    if (!event || !suggestion) return;
    setBusy(true);
    void MailService.SaveCalendarNote("", mailId, event)
      .then(() => {
        setSuggestion({ ...suggestion, saved: true });
        setEditing(false);
      })
      .catch(error)
      .finally(() => setBusy(false));
  };
  const jump = () => {
    if (!event) return;
    const date = new Date(event.startAtMs);
    focusCalendarEvent(
      workspace.activeProfileId,
      event.isAllDay ? new Date(`${dayKey(date, true)}T12:00`) : date,
      `extracted-${mailId}`,
    );
    workspace.setScreen("calendar");
  };
  const displayTime =
    event &&
    `${new Intl.DateTimeFormat(lang, {
      dateStyle: "medium",
      timeZone: event.isAllDay ? "UTC" : undefined,
    }).format(
      event.startAtMs,
    )} · ${eventTime(event.startAtMs, event.endAtMs, Boolean(event.isAllDay), lang)}`;
  return (
    <section className={suggestion ? "cal-suggestion" : undefined}>
      {suggestion === undefined && (
        <button
          type="button"
          className="btn btn-ai btn-sm"
          disabled={busy}
          onClick={() => setConsent(true)}
        >
          <Icon name="sparkle" size={14} />
          {t(busy ? "calendar.extracting" : "calendar.extract")}
        </button>
      )}
      {suggestion === null && (
        <p className="text-muted" role="status">
          {t("calendar.noneFound")}
        </p>
      )}
      {suggestion && event && (
        <>
          <header className="cal-row">
            <strong>{t("calendar.extractTitle")}</strong>
            <span className="pill pill-accent">{t("calendar.aiSource")}</span>
          </header>
          {editing ? (
            <CalendarEventFields
              event={event}
              onChange={(next) => setSuggestion({ ...suggestion, event: next })}
            />
          ) : (
            <div>
              <strong>{event.title}</strong>
              <p className="text-xs text-muted">{displayTime}</p>
              {event.location && <p>{event.location}</p>}
            </div>
          )}
          {!suggestion.saved && !editing && (
            <span
              className="cal-inline-status"
              title={suggestion.hint}
              data-status={suggestion.conflict ? "conflict" : "accepted"}
            >
              {t(suggestion.conflict ? "calendar.conflict" : "calendar.free")}
            </span>
          )}
          <div className="cal-action-group">
            {suggestion.saved ? (
              <>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={jump}
                >
                  {t("calendar.saved")} ↗
                </button>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  disabled={busy}
                  onClick={() => {
                    setBusy(true);
                    void MailService.RemoveCalendarSuggestion(mailId)
                      .then(() =>
                        setSuggestion({ ...suggestion, saved: false }),
                      )
                      .catch(error)
                      .finally(() => setBusy(false));
                  }}
                >
                  {t("calendar.remove")}
                </button>
              </>
            ) : (
              <>
                <button
                  type="button"
                  className={`btn btn-sm ${suggestion.conflict ? "btn-secondary" : "btn-primary"}`}
                  disabled={
                    busy ||
                    !event.title?.trim() ||
                    !event.startAtMs ||
                    event.endAtMs <= event.startAtMs
                  }
                  onClick={save}
                >
                  {t(
                    suggestion.conflict
                      ? "calendar.saveAnyway"
                      : "calendar.save",
                  )}
                </button>
                {!editing && (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => setEditing(true)}
                  >
                    {t("calendar.edit")}
                  </button>
                )}
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  onClick={() => {
                    setSuggestion(undefined);
                    setEditing(false);
                  }}
                >
                  {t("calendar.dismiss")}
                </button>
              </>
            )}
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => {
                void MailService.ExportCalendarNote(event).catch(error);
              }}
            >
              {t("calendar.export")}
            </button>
          </div>
        </>
      )}
      {consent && (
        <CalendarExtractionConsent
          onClose={() => setConsent(false)}
          onConfirm={extract}
        />
      )}
    </section>
  );
}
