import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MailItem } from "../../../types/mail";
import {
  canExtractMailSchedule,
  requestMailScheduleExtraction,
  useMailScheduleExtractEntry,
} from "../../calendar/calendarExtractBus";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";

export function ReaderScheduleAction({ mail }: { mail: MailItem }) {
  const { t } = useI18n();
  const { workspace, aiStore } = useApp();
  const entry = useMailScheduleExtractEntry(mail.id);
  if (
    entry.active ||
    !canExtractMailSchedule(
      mail,
      workspace.settings.aiEnabled,
      isWailsDesktop(),
      aiStore.isSensitiveBlocked(mail),
    )
  )
    return null;
  return (
    <Button
      variant="plain"
      className="reader-ai-action reader-extract-schedule-chip"
      aria-label={t("calendar.extract")}
      title={t("calendar.extract")}
      disabled={entry.busy}
      onClick={() => requestMailScheduleExtraction(mail.id)}
    >
      <Icon name="calendar" size={15} />
      <span>{t("ai.scheduleAction")}</span>
    </Button>
  );
}
