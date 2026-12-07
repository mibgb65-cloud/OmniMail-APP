import type { CalendarAttendee } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { responses } from "./CalendarRsvpButtons";

export function CalendarAttendeesSection({
  attendees,
}: {
  attendees: CalendarAttendee[];
}) {
  const { t } = useI18n();
  if (!attendees.length) return null;
  const acceptedCnt = attendees.filter(
    (a) => a.status === "accepted" || a.status === "organizer",
  ).length;
  const tentativeCnt = attendees.filter((a) => a.status === "tentative").length;

  return (
    <section className="cal-attendees-section">
      <div className="cal-row cal-section-head">
        <strong>
          {t("reader.icsAttendeesCount", { count: attendees.length })}
        </strong>
        <span className="cal-attendee-summary">
          {[
            acceptedCnt > 0 && `${acceptedCnt} ${t("calendar.accepted")}`,
            tentativeCnt > 0 && `${tentativeCnt} ${t("calendar.tentative")}`,
          ]
            .filter(Boolean)
            .join(" · ")}
        </span>
      </div>
      <div className="cal-attendees">
        {attendees.map((a, i) => (
          <div
            key={a.email ?? `${a.name}/${i}`}
            className="cal-row cal-attendee-row"
          >
            <span className="truncate" title={a.email}>
              {a.name}
            </span>
            <span className="cal-inline-status" data-status={a.status}>
              {t(
                responses.find((status) => status === a.status)
                  ? `calendar.${a.status as (typeof responses)[number]}`
                  : a.status === "organizer"
                    ? "calendar.organizer"
                    : "calendar.pending",
              )}
            </span>
          </div>
        ))}
      </div>
    </section>
  );
}
