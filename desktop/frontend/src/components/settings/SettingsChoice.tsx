import { Button } from "../ui/button";
import { SettingDescription } from "./SettingDescription";

interface Choice<T extends string> {
  value: T;
  label: string;
  lang?: string;
}
interface SettingsChoiceProps<T extends string> {
  title: string;
  desc?: string;
  value: T;
  choices: readonly Choice<T>[];
  onChange: (value: T) => void;
}
export function SettingsChoice<T extends string>({
  title,
  desc,
  value,
  choices,
  onChange,
}: SettingsChoiceProps<T>) {
  return (
    <div className="settings-row">
      <SettingDescription heading={title} desc={desc} />
      <div className="settings-choice" role="group" aria-label={title}>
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
            {option.label}
          </Button>
        ))}
      </div>
    </div>
  );
}
