import { useId, useState, type ReactNode } from "react";
import { Button } from "../ui/button";
import { Icon, type IconName } from "../common/Icon";

interface SettingsGroupProps {
  title: string;
  icon?: IconName;
  summary?: ReactNode;
  children: ReactNode;
  defaultOpen?: boolean;
  open?: boolean;
  onOpenChange?: (value: boolean) => void;
}

export function SettingsGroup({
  title,
  icon,
  summary,
  children,
  defaultOpen = false,
  open: controlled,
  onOpenChange,
}: SettingsGroupProps) {
  const bodyId = useId();
  const [expanded, setExpanded] = useState(defaultOpen);
  const open = controlled ?? expanded;
  const [visited, setVisited] = useState(open);
  const toggle = () => {
    setVisited(true);
    if (controlled === undefined) setExpanded(!open);
    onOpenChange?.(!open);
  };
  return (
    <section className="settings-group">
      <Button
        variant="plain"
        className="settings-group-toggle"
        aria-expanded={open}
        aria-controls={bodyId}
        aria-label={title}
        onClick={toggle}
      >
        {icon && <Icon name={icon} size={16} />}
        <span className="settings-group-title">{title}</span>
        {!open && summary && (
          <span className="settings-group-summary truncate">{summary}</span>
        )}
        <Icon name="chevronDown" size={14} className="settings-group-chevron" />
      </Button>
      <div id={bodyId} className="settings-group-body" hidden={!open}>
        {(open || visited) && children}
      </div>
    </section>
  );
}
