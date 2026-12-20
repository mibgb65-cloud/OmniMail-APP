import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useApp } from "../../state/AppContext";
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

export function AiScheduleSuggestionCard(props: {
  mailId: string;
  accountId?: string;
  showIdleTrigger?: boolean;
}) {
  const { workspace } = useApp();
  return (
    <ScheduleSuggestion
      key={workspace.activeProfileId + ":" + props.mailId}
      {...props}
    />
  );
}

function ScheduleSuggestion({
  mailId,
  accountId,
  showIdleTrigger = true,
}: {
  mailId: string;
  accountId?: string;
  showIdleTrigger?: boolean;
}) {
  const { t } = useI18n();
  const ctrl = useAiScheduleController(mailId, accountId);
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
        <Button
          variant="ai"
          size="sm"
          disabled={busy}
          onClick={() => ctrl.setConsent(true)}
        >
          <Icon name="omniAi" size={16} />
          <span>{t("calendar.extract")}</span>
        </Button>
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
              <Icon name="omniAi" size={16} />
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
              <Badge variant="ai">{t("calendar.aiSource")}</Badge>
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
                  <Button size="sm" onClick={ctrl.jump}>
                    <Icon name="calendar" size={13} />
                    <span>{t("calendar.saved")} ↗</span>
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={busy}
                    onClick={ctrl.remove}
                  >
                    {t("calendar.remove")}
                  </Button>
                </>
              ) : (
                <>
                  <Button
                    variant={conflict ? "secondary" : "default"}
                    size="sm"
                    disabled={busy || !canSave}
                    onClick={ctrl.save}
                  >
                    <Icon name="plus" size={13} />
                    <span>
                      {t(conflict ? "calendar.saveAnyway" : "calendar.save")}
                    </span>
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={busy}
                    onClick={() => ctrl.setEditing(!editing)}
                  >
                    {t(editing ? "calendar.doneEdit" : "calendar.edit")}
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={busy}
                    onClick={() => {
                      ctrl.setSuggestion(undefined);
                      ctrl.setEditing(false);
                    }}
                  >
                    {t("calendar.dismiss")}
                  </Button>
                </>
              )}
            </div>
            <Button
              variant="secondary"
              size="sm"
              disabled={!canSave}
              onClick={ctrl.exportIcs}
            >
              <Icon name="download" size={13} />
              <span>{t("calendar.export")}</span>
            </Button>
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
