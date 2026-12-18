import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { ToggleSwitch } from "../common/ModalShell";
import { Tooltip } from "../common/Tooltip";

export function CalendarPreferences() {
  const { t } = useI18n();
  const { workspace } = useApp();
  return (
    <footer className="cal-preferences">
      <div className="cal-row cal-pref-row">
        <Tooltip label={t("calendar.reminderHint")} placement="top">
          <span>{t("calendar.reminders")}</span>
        </Tooltip>
        <ToggleSwitch
          ariaLabel={t("calendar.reminders")}
          checked={Boolean(workspace.settings.calendarReminders)}
          onChange={(calendarReminders) =>
            workspace.updateSettings({ calendarReminders })
          }
        />
      </div>
      <div className="cal-row cal-pref-row">
        <span>{t("calendar.countdown")}</span>
        <ToggleSwitch
          ariaLabel={t("calendar.countdown")}
          checked={workspace.settings.calendarCountdown !== false}
          onChange={(calendarCountdown) =>
            workspace.updateSettings({ calendarCountdown })
          }
        />
      </div>
    </footer>
  );
}
