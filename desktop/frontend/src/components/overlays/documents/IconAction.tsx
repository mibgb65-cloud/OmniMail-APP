import { Button } from "../../ui/button";
import { Icon, type IconName } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function IconAction({
  icon,
  label,
  shortcut,
  onClick,
  disabled,
  pressed,
}: {
  icon: IconName;
  label: string;
  shortcut?: string;
  onClick: () => void;
  disabled?: boolean;
  pressed?: boolean;
}) {
  return (
    <Tooltip label={label} shortcut={shortcut}>
      <Button
        variant="icon"
        aria-label={label}
        aria-pressed={pressed}
        onClick={onClick}
        disabled={disabled}
      >
        <Icon name={icon} size={16} />
      </Button>
    </Tooltip>
  );
}
