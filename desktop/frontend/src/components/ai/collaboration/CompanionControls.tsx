import type { Ref } from "react";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import "../../../styles/agent-companion-controls.css";

type ControlsProps = {
  engineName: string;
  label: string;
  title?: string;
  expanded: boolean;
  canStop: boolean;
  stopping: boolean;
  toggle: Ref<HTMLButtonElement>;
  toggleLabel: string;
  stopLabel: string;
  closeLabel: string;
  act: (action: "stop" | "collapse" | "expand" | "close") => void;
};

export function CompanionControls({
  engineName,
  label,
  title,
  expanded,
  canStop,
  stopping,
  toggle,
  toggleLabel,
  stopLabel,
  closeLabel,
  act,
}: ControlsProps) {
  return (
    <>
      <div className="companion-info">
        <span className="companion-label truncate" role="status">
          {expanded ? engineName : label}
        </span>
        {expanded ? (
          <span className="companion-state truncate" role="status">
            {label}
          </span>
        ) : (
          title && <span className="companion-state truncate">{title}</span>
        )}
      </div>
      {canStop && (
        <Button
          variant="plain"
          className="companion-stop"
          aria-label={stopLabel}
          title={stopLabel}
          disabled={stopping}
          onClick={() => act("stop")}
        >
          <Icon name="square" size={14} />
        </Button>
      )}
      <Button
        variant="plain"
        ref={toggle}
        className="companion-toggle"
        aria-label={toggleLabel}
        title={toggleLabel}
        aria-expanded={expanded}
        onClick={() => act(expanded ? "collapse" : "expand")}
      >
        <Icon name={expanded ? "minus" : "chevronUp"} size={15} />
      </Button>
      <Button
        variant="plain"
        className="companion-close"
        aria-label={closeLabel}
        title={closeLabel}
        onClick={() => act("close")}
      >
        <Icon name="x" size={15} />
      </Button>
    </>
  );
}
