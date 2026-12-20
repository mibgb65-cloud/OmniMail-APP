import { Switch } from "../ui/switch";
import { SettingDescription } from "./SettingDescription";
export function SwitchRow({
  heading,
  desc,
  checked,
  disabled,
  onChange,
}: {
  heading: string;
  desc?: string;
  checked: boolean;
  disabled?: boolean;
  onChange: (next: boolean) => void;
}) {
  return (
    <div className="settings-row">
      <SettingDescription heading={heading} desc={desc} />
      <Switch
        checked={checked}
        disabled={disabled}
        aria-label={heading}
        onCheckedChange={onChange}
      />
    </div>
  );
}
