import type { CSSProperties, ReactNode } from "react";
import { Checkbox as CheckboxControl } from "../ui/checkbox";

interface CheckboxProps {
  checked: boolean;
  indeterminate?: boolean;
  onChange: (next: boolean) => void;
  children?: ReactNode;
  size?: "sm" | "md";
  disabled?: boolean;
  ariaLabel?: string;
  style?: CSSProperties;
}

export function Checkbox({
  checked,
  indeterminate = false,
  onChange,
  children,
  size = "md",
  disabled = false,
  ariaLabel,
  style,
}: CheckboxProps) {
  const isMixed = indeterminate && !checked;
  const nextVal = isMixed ? true : !checked;
  const box = (
    <CheckboxControl
      size={size}
      checked={isMixed ? "indeterminate" : checked}
      aria-label={ariaLabel}
      disabled={disabled}
      onClick={(event) => event.stopPropagation()}
      onCheckedChange={(next) => onChange(next === true)}
    />
  );
  if (!children) return box;

  return (
    <div
      className="checkbox-row"
      data-disabled={disabled ? "true" : undefined}
      style={style}
      onClick={(e) => {
        if (disabled || (e.target as HTMLElement).closest("button")) return;
        onChange(nextVal);
      }}
    >
      {box}
      <span style={{ flex: 1, minWidth: 0 }}>{children}</span>
    </div>
  );
}
