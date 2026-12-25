import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import { DurationField } from "./DurationField";
import type { EditWorkflow } from "./workflow";
import { Switch } from "../../ui/switch";
import { CustomSelect } from "../../common/CustomSelect";
import { DateTimePicker } from "../../common/DateTimePicker";
import { Input } from "../../ui/input";
import { schedules, type Task } from "./tasks";

type Props = { task: Task; patch: (fields: Partial<Task>) => void };

export function TimeTrigger({ task, patch, w, change }: Props & EditWorkflow) {
  const { t } = useI18n();
  const basic = (w.actions ?? []).filter((a) =>
    ["agent", "notify", "todo"].includes(a.type),
  );
  return (
    <>
      <div className="settings-row">
        <span className="settings-field-title">
          {t("automation.frequency")}
        </span>
        <CustomSelect
          value={task.cadence}
          ariaLabel={t("automation.frequency")}
          onChange={(cadence) =>
            patch({
              cadence,
              workflow: {
                ...w,
                monthDay: w.monthDay ?? 1,
                interval: w.interval ?? 60,
              },
            })
          }
          options={schedules.map((value) => ({
            value,
            label:
              value === "monthly" || value === "interval"
                ? t(`workflow.${value}`)
                : t(`automation.${value}`),
          }))}
        />
      </div>
      {task.cadence === "monthly" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("workflow.monthDay")}</span>
          <CustomSelect
            value={w.monthDay ?? 1}
            ariaLabel={t("workflow.monthDay")}
            onChange={(day) => change({ monthDay: Number(day) })}
            options={[
              { value: -1, label: t("workflow.lastDay") },
              { value: -2, label: t("workflow.lastWeekday") },
              ...Array.from({ length: 31 }, (_, index) => ({
                value: index + 1,
                label: t("workflow.dayOfMonth", { day: index + 1 }),
              })),
            ]}
          />
        </div>
      )}
      {task.cadence === "weekly" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("automation.day")}</span>
          <CustomSelect
            value={task.weekday}
            ariaLabel={t("automation.day")}
            onChange={(day) => patch({ weekday: Number(day) })}
            options={t("automation.week")
              .split(",")
              .map((label, value) => ({ label, value }))}
          />
        </div>
      )}
      {task.cadence === "once" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("automation.date")}</span>
          <DateTimePicker
            mode="date"
            ariaLabel={t("automation.date")}
            value={task.localDate}
            onChange={(localDate) => patch({ localDate })}
          />
        </div>
      )}
      {task.cadence === "interval" ? (
        <DurationField
          label={t("workflow.interval")}
          minutes={w.interval ?? 60}
          set={(interval) => change({ interval })}
        />
      ) : (
        <Label className="settings-row">
          <span className="settings-field-title">{t("common.timeLabel")}</span>
          <Input
            type="time"
            value={task.localTime}
            onChange={(e) => patch({ localTime: e.target.value })}
          />
        </Label>
      )}
      <div className="settings-row">
        <span className="settings-field-title">{t("workflow.filterMail")}</span>
        <Switch
          checked={Boolean(w.filterMail)}
          aria-label={t("workflow.filterMail")}
          onCheckedChange={(filterMail) =>
            change(
              filterMail
                ? { filterMail }
                : {
                    filterMail,
                    conditions: [],
                    exclude: [],
                    view: undefined,
                    accounts: [],
                    batch: undefined,
                    oncePerMail: false,
                    skipAutomatic: false,
                    actions: basic.length ? basic : [{ type: "notify" }],
                  },
            )
          }
        />
      </div>
    </>
  );
}
