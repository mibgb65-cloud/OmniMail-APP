import { Button } from "../ui/button";
import { Icon, type IconName } from "../common/Icon";
import { SettingDescription } from "./SettingDescription";

interface Choice<T extends string> {
  value: T;
  label: string;
  icon?: IconName;
  lang?: string;
}
interface SettingsChoiceProps<T extends string> {
  title: string;
  desc?: string;
  value: T;
  choices: readonly Choice<T>[];
  onChange: (value: T) => void;
  className?: string;
}
export function SettingsChoice<T extends string>({
  title,
  desc,
  value,
  choices,
  onChange,
  className,
}: SettingsChoiceProps<T>) {
  return (
    <div className="settings-row">
      <SettingDescription heading={title} desc={desc} />
      <div
        className={
          className ? `settings-choice ${className}` : "settings-choice"
        }
        role="group"
        aria-label={title}
      >
        {choices.map((option) => (
          <Button
            key={option.value}
            size="sm"
            lang={option.lang}
            variant="plain"
            className="settings-choice-item"
            aria-pressed={value === option.value}
            onClick={() => onChange(option.value)}
          >
            {option.icon ? (
              <Icon name={option.icon} size={14} />
            ) : (
              <Icon name="check" size={13} className="settings-choice-check" />
            )}
            {option.label}
          </Button>
        ))}
      </div>
    </div>
  );
}
