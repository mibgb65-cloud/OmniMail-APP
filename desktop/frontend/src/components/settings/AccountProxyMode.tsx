import { useRef, type KeyboardEvent } from "react";
import { useI18n } from "../../i18n";
import type { AccountProxyMode as Mode } from "../../services/accountProxyApi";

const modes: readonly Mode[] = ["inherit", "custom", "off"];

const LABEL_KEYS: Record<
  Mode,
  | "networkProxy.accountInherit"
  | "networkProxy.accountCustom"
  | "networkProxy.accountOff"
> = {
  inherit: "networkProxy.accountInherit",
  custom: "networkProxy.accountCustom",
  off: "networkProxy.accountOff",
};

export function AccountProxyMode({
  value,
  disabled,
  onChange,
}: {
  value: Mode;
  disabled?: boolean;
  onChange: (value: Mode) => void;
}) {
  const { t } = useI18n();
  const group = useRef<HTMLDivElement>(null);

  function keyboard(event: KeyboardEvent<HTMLDivElement>) {
    const index = Math.max(0, modes.indexOf(value));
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
      className="network-proxy-modes"
      role="radiogroup"
      aria-label={t("networkProxy.mode")}
      onKeyDown={keyboard}
    >
      {modes.map((mode) => (
        <button
          key={mode}
          type="button"
          role="radio"
          value={mode}
          disabled={disabled}
          aria-checked={value === mode}
          tabIndex={value === mode ? 0 : -1}
          onClick={() => onChange(mode)}
        >
          {t(LABEL_KEYS[mode])}
        </button>
      ))}
    </div>
  );
}
