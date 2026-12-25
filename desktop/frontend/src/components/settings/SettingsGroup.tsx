import { useId, useState, type ReactNode } from "react";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";

export function SettingsSection({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  const id = useId();
  return (
    <section className="settings-card" aria-labelledby={id}>
      <h3 id={id} className="settings-section-title">
        {title}
      </h3>
      {children}
    </section>
  );
}

interface SettingsGroupProps {
  title: string;
  summary?: ReactNode;
  children: ReactNode;
  defaultOpen?: boolean;
}

export function SettingsGroup({
  title,
  summary,
  children,
  defaultOpen = false,
}: SettingsGroupProps) {
  const bodyId = useId();
  const [open, setOpen] = useState(defaultOpen);
  const [visited, setVisited] = useState(open);
  const toggle = () => {
    setVisited(true);
    setOpen(!open);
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
