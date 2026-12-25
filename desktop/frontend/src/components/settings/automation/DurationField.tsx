import { useState } from "react";
import { useI18n } from "../../../i18n";
import { CustomSelect } from "../../common/CustomSelect";
import { Input } from "../../ui/input";

type Props = {
  label: string;
  minutes?: number;
  workdays?: number;
  maxMinutes?: number;
  allowWorkdays?: boolean;
  set: (minutes: number, workdays: number) => void;
};
export function DurationField({
  label,
  minutes = 0,
  workdays = 0,
  maxMinutes = 525600,
  allowWorkdays,
  set,
}: Props) {
  const { t } = useI18n();
  const [unit, setUnit] = useState(() =>
    workdays
      ? 0
      : minutes && minutes % 1440 === 0
        ? 1440
        : minutes && minutes % 60 === 0
          ? 60
          : 1,
  );
  const count = unit ? minutes / unit : workdays;
  const options = [
    { value: 1, label: t("workflow.minutes") },
    { value: 60, label: t("workflow.hours") },
    { value: 1440, label: t("workflow.days") },
  ];
  if (allowWorkdays) options.push({ value: 0, label: t("workflow.workdays") });
  function update(next: number, amount: number) {
    setUnit(next);
    set(amount * next, next === 0 ? amount : 0);
  }
  return (
    <div className="settings-row">
      <span className="settings-field-title">{label}</span>
      <div className="automation-duration">
        <Input
          aria-label={label}
          type="number"
          min={1}
          max={unit ? Math.floor(maxMinutes / unit) : 365}
          value={count || ""}
          onChange={(e) => update(unit, Number(e.target.value))}
        />
        <CustomSelect
          fullWidth
          ariaLabel={label}
          value={unit}
          options={options}
          onChange={(next) => update(Number(next), count)}
        />
      </div>
    </div>
  );
}
