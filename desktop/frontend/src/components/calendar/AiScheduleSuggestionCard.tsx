import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import {
  AiScheduleEmptyBar,
  AiScheduleLoadingCard,
  AiSchedulePreviewBody,
} from "./AiSchedulePreviewBody";
import { CalendarEventFields } from "./CalendarEventFields";
import { CalendarExtractionConsent } from "./CalendarExtractionConsent";
import { useAiScheduleController } from "./useAiScheduleController";

export function AiScheduleSuggestionCard({
  mailId,
  showIdleTrigger = true,
}: {
  mailId: string;
  showIdleTrigger?: boolean;
}) {
  const { t } = useI18n();
  const ctrl = useAiScheduleController(mailId);
  if (!ctrl.enabled) return null;

  const { suggestion, event, extracting, acting, editing, conflict } = ctrl;
  const busy = extracting || acting;
  const showCard = Boolean(extracting || suggestion !== undefined);
  const canSave = Boolean(
    event?.title?.trim() && event.startAtMs && event.endAtMs > event.startAtMs,
  );

  return (
    <>
      {!showCard && showIdleTrigger && (
        <button
          type="button"
          className="btn btn-ai btn-sm"
          disabled={busy}
          onClick={() => ctrl.setConsent(true)}
        >
          <Icon name="sparkle" size={14} />
          <span>{t("calendar.extract")}</span>
        </button>
      )}

      {extracting && <AiScheduleLoadingCard />}

      {!extracting && suggestion === null && (
        <AiScheduleEmptyBar
          onRetry={() => ctrl.setConsent(true)}
          onDismiss={() => ctrl.setSuggestion(undefined)}
        />
      )}

      {!extracting && suggestion && event && (
        <section className="cal-suggestion">
          <header className="cal-row cal-ai-head">
            <span className="cal-ai-head-title">
              <Icon name="sparkle" size={14} />
              <strong>{t("calendar.extractTitle")}</strong>
            </span>
            <div className="cal-action-group">
              <span
                className="cal-inline-status"
                title={suggestion.hint}
                data-status={
                  suggestion.saved
                    ? "local"
                    : conflict
                      ? "conflict"
                      : "accepted"
                }
              >
                {t(
                  suggestion.saved
                    ? "calendar.saved"
                    : conflict
                      ? "calendar.conflict"
                      : "calendar.free",
                )}
              </span>
              <span className="pill pill-ai">{t("calendar.aiSource")}</span>
            </div>
          </header>

          {editing ? (
            <CalendarEventFields
              event={event}
              onChange={(next) =>
                ctrl.setSuggestion({ ...suggestion, event: next })
              }
            />
          ) : (
            <AiSchedulePreviewBody event={event} />
          )}

          <footer className="cal-row cal-ai-foot">
            <div className="cal-action-group">
              {suggestion.saved ? (
                <>
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    onClick={ctrl.jump}
                  >
                    <Icon name="calendar" size={13} />
                    <span>{t("calendar.saved")} ↗</span>
                  </button>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={busy}
                    onClick={ctrl.remove}
                  >
                    {t("calendar.remove")}
                  </button>
                </>
              ) : (
                <>
                  <button
                    type="button"
                    className={`btn btn-sm ${conflict ? "btn-secondary" : "btn-primary"}`}
                    disabled={busy || !canSave}
                    onClick={ctrl.save}
                  >
                    <Icon name="plus" size={13} />
                    <span>
                      {t(conflict ? "calendar.saveAnyway" : "calendar.save")}
                    </span>
                  </button>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={busy}
                    onClick={() => ctrl.setEditing(!editing)}
                  >
                    {t(editing ? "calendar.doneEdit" : "calendar.edit")}
                  </button>
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    disabled={busy}
                    onClick={() => {
                      ctrl.setSuggestion(undefined);
                      ctrl.setEditing(false);
                    }}
                  >
                    {t("calendar.dismiss")}
                  </button>
                </>
              )}
            </div>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={!canSave}
              onClick={ctrl.exportIcs}
            >
              <Icon name="download" size={13} />
              <span>{t("calendar.export")}</span>
            </button>
          </footer>
        </section>
      )}

      <CalendarExtractionConsent
        open={ctrl.consent}
        onClose={() => ctrl.setConsent(false)}
        onConfirm={ctrl.extract}
      />
    </>
  );
}
