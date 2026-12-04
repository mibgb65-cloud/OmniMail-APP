import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { ToggleSwitch } from "../common/ModalShell";

export function CalendarPreferences() {
  const { t } = useI18n();
  const { workspace } = useApp();
  return (
    <div className="cal-preferences">
      <div className="cal-row">
        {t("calendar.reminders")}
        <ToggleSwitch
          ariaLabel={t("calendar.reminders")}
          checked={Boolean(workspace.settings.calendarReminders)}
          onChange={(calendarReminders) =>
            workspace.updateSettings({ calendarReminders })
          }
        />
      </div>
      <div className="cal-row">
        {t("calendar.countdown")}
        <ToggleSwitch
          ariaLabel={t("calendar.countdown")}
          checked={workspace.settings.calendarCountdown !== false}
          onChange={(calendarCountdown) =>
            workspace.updateSettings({ calendarCountdown })
          }
        />
      </div>
    </div>
  );
}
