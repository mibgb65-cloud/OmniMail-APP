import { Button } from "../ui/button";
import { useRef, type KeyboardEvent } from "react";
import { useI18n } from "../../i18n";
import type { ProxyMode } from "../../types/settings";

const modes = ["system", "custom", "off"] as const;

export function NetworkProxyMode({
  value,
  disabled,
  onChange,
}: {
  value: ProxyMode;
  disabled: boolean;
  onChange: (value: ProxyMode) => void;
}) {
  const { t } = useI18n();
  const group = useRef<HTMLDivElement>(null);

  function keyboard(event: KeyboardEvent<HTMLDivElement>) {
    const index = modes.indexOf(value);
    let next: number;
    switch (event.key) {
      case "ArrowLeft":
      case "ArrowUp":
        next = (index + modes.length - 1) % modes.length;
        break;
      case "ArrowRight":
      case "ArrowDown":
        next = (index + 1) % modes.length;
        break;
      case "Home":
        next = 0;
        break;
      case "End":
        next = modes.length - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    onChange(modes[next]);
    group.current?.querySelectorAll("button")[next]?.focus();
  }

  return (
    <div
      ref={group}
      className="settings-choice"
      role="radiogroup"
      aria-label={t("networkProxy.mode")}
      onKeyDown={keyboard}
    >
      {modes.map((mode) => (
        <Button
          variant="plain"
          key={mode}
          className="settings-choice-item"
          role="radio"
          value={mode}
          disabled={disabled}
          aria-checked={value === mode}
          tabIndex={value === mode ? 0 : -1}
          onClick={() => onChange(mode)}
        >
          {t(`networkProxy.${mode}`)}
        </Button>
      ))}
    </div>
  );
}
