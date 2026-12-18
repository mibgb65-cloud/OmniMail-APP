import { useI18n } from "../../i18n";
import type { MailItem } from "../../types/mail";
import { Icon } from "../common/Icon";
import { Badge } from "../ui/badge";

export function MailInvitationBadges({
  invite,
}: {
  invite: NonNullable<MailItem["meetingInvite"]>;
}) {
  const { t } = useI18n();
  return (
    <div className="cal-action-group">
      <Badge variant="accent">
        <Icon name="calendar" size={12} />
        <span>
          {invite.dateTimeText?.replace("全天", t("calendar.allDay")) ||
            t("calendar.invite")}
        </span>
      </Badge>
      {invite.prevDateTimeText && (
        <Badge variant="accent">{t("calendar.rescheduled")}</Badge>
      )}
      {invite.method === "CANCEL" ? (
        <Badge variant="destructive">{t("calendar.cancelled")}</Badge>
      ) : (
        invite.conflictStatus === "conflict" && (
          <Badge variant="warning">{t("calendar.conflict")}</Badge>
        )
      )}
    </div>
  );
}
