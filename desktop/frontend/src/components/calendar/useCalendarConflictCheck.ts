import { useEffect, useState } from "react";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { isWailsDesktop } from "../../state/storageHelpers";

export function useCalendarConflictCheck(
  event?: ComposeCalendarInput,
  enabled = true,
): boolean | undefined {
  const [check, setCheck] = useState<{ key: string; conflict: boolean }>();
  const start = event?.startAtMs ?? 0;
  const end = event?.endAtMs ?? 0;
  const allDay = Boolean(event?.isAllDay);
  const key = `${start}/${end}/${allDay}`;

  useEffect(() => {
    if (!enabled || !event || !isWailsDesktop() || !start || end <= start) {
      return;
    }
    let active = true;
    const timer = window.setTimeout(() => {
      void MailService.ListCalendarEvents(start, end)
        .then((rows) => {
          if (!active) return;
          setCheck({
            key,
            conflict: (rows ?? []).some(
              (row) =>
                row.isAllDay === allDay &&
                row.method !== "CANCEL" &&
                ["accepted", "tentative", "organizer"].includes(row.rsvp),
            ),
          });
        })
        .catch(() => undefined);
    }, 220);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [allDay, enabled, end, event, key, start]);

  return check?.key === key ? check.conflict : undefined;
}
