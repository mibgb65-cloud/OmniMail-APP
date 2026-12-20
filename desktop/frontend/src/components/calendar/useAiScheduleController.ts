import { useEffect, useRef, useState } from "react";
import * as AiService from "../../../bindings/omnimail/services/aiservice";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { CalendarSuggestion } from "../../../bindings/omnimail/internal/ai/models";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import {
  setMailScheduleConsent,
  syncMailScheduleExtractState,
  useMailScheduleExtractEntry,
} from "./calendarExtractBus";
import { browserZone, eventAnchorDate } from "./calendarDates";
import { focusCalendarEvent } from "./calendarNavigation";
import { useCalendarConflictCheck } from "./useCalendarConflictCheck";

export function useAiScheduleController(mailId: string, accountId?: string) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const busEntry = useMailScheduleExtractEntry(mailId);
  const userActedRef = useRef(false);
  const operation = useRef({ active: false, extracting: false });
  const [editing, setEditing] = useState(false);
  const [extracting, setExtracting] = useState(false);
  const [acting, setActing] = useState(false);
  const [suggestion, setSuggestion] = useState<
    CalendarSuggestion | null | undefined
  >();

  const enabled = Boolean(workspace.settings.aiEnabled && isWailsDesktop());
  const consent = enabled && busEntry.consentOpen;
  const setConsent = (open: boolean) => setMailScheduleConsent(mailId, open);
  const event = suggestion?.event;
  const liveConflict = useCalendarConflictCheck(event, Boolean(event));
  const conflict = liveConflict ?? Boolean(suggestion?.conflict);

  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    operation.current.active = true;
    const current = operation.current;
    void AiService.GetCachedCalendarSuggestion(mailId, browserZone())
      .then((cached) => {
        if (alive && !userActedRef.current && cached) setSuggestion(cached);
      })
      .catch(() => undefined);
    return () => {
      alive = false;
      current.active = false;
      setMailScheduleConsent(mailId, false);
    };
  }, [enabled, mailId]);

  useEffect(() => {
    const active = Boolean(suggestion || extracting || suggestion === null);
    syncMailScheduleExtractState(mailId, active, extracting || acting);
    return () => syncMailScheduleExtractState(mailId, false, false);
  }, [acting, extracting, mailId, suggestion]);

  const reportError = (err: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: t("calendar.failed"),
      detail: parseBackendError(err).message,
    });

  const extract = () => {
    const current = operation.current;
    if (!enabled || !current.active || current.extracting) return;
    current.extracting = true;
    userActedRef.current = true;
    setConsent(false);
    setExtracting(true);
    void AiService.ExtractCalendarSuggestion(mailId, browserZone(), true)
      .then((next) => {
        if (current.active) setSuggestion(next);
      })
      .catch((err) => {
        if (current.active) reportError(err);
      })
      .finally(() => {
        current.extracting = false;
        if (current.active) setExtracting(false);
      });
  };

  const save = () => {
    if (!event || !suggestion) return;
    userActedRef.current = true;
    setActing(true);
    void MailService.SaveCalendarNote("", mailId, event)
      .then(() => {
        setSuggestion({ ...suggestion, saved: true });
        setEditing(false);
        toastStore.pushToast({
          tone: "success",
          title: t("calendar.savedNoteToast", { title: event.title }),
        });
      })
      .catch(reportError)
      .finally(() => setActing(false));
  };

  const remove = () => {
    if (!suggestion) return;
    userActedRef.current = true;
    setActing(true);
    void MailService.RemoveCalendarSuggestion(mailId)
      .then(() => {
        setSuggestion({ ...suggestion, saved: false });
        toastStore.pushToast({
          tone: "info",
          title: t("calendar.removedToast"),
        });
      })
      .catch(reportError)
      .finally(() => setActing(false));
  };

  const exportIcs = () => {
    if (!event) return;
    void MailService.ExportCalendarNote(event)
      .then((path) => {
        if (path) {
          toastStore.pushToast({
            tone: "info",
            title: t("toasts.exportedIcsTitle"),
            detail: path,
          });
        }
      })
      .catch(reportError);
  };

  const jump = () => {
    if (!event) return;
    focusCalendarEvent(
      workspace.activeProfileId,
      eventAnchorDate(event),
      `extracted-${mailId}`,
      undefined,
      accountId,
    );
    workspace.setScreen("calendar");
  };

  return {
    enabled,
    consent,
    setConsent,
    editing,
    setEditing,
    extracting,
    acting,
    suggestion,
    setSuggestion: (next: CalendarSuggestion | null | undefined) => {
      userActedRef.current = true;
      setSuggestion(next);
    },
    event,
    conflict,
    extract,
    save,
    remove,
    exportIcs,
    jump,
  };
}
