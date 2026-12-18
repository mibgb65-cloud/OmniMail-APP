import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { MeetingInvite } from "../../../types/mail";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";

export function InviteDetails({ invite }: { invite: MeetingInvite }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const { description, attendees = [], organizerName } = invite;
  if (!attendees.length && !description && !organizerName) return null;
  return (
    <details
      className="ics-details"
      onToggle={(event) => setOpen(event.currentTarget.open)}
    >
      <summary>
        {organizerName && (
          <span>
            {t("calendar.organizer")} · {organizerName}
          </span>
        )}
        {attendees.length
          ? t("reader.icsAttendeesCount", { count: attendees.length })
          : t("calendar.inviteDetails")}
      </summary>
      {open && (
        <FadeScroll
          className="ics-details-scroll"
          label={t("calendar.inviteDetails")}
        >
          {description && <p className="cal-description">{description}</p>}
          <div className="cal-action-group">
            {attendees.map((person, index) => (
              <span
                key={index}
                className="cal-inline-status"
                data-status={person.status}
                title={person.email}
              >
                <strong>{person.name}</strong> ·{" "}
                {t(`calendar.${person.status}`)}
              </span>
            ))}
          </div>
        </FadeScroll>
      )}
    </details>
  );
}
