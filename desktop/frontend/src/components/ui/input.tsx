import type { ComponentProps } from "react";
import { cn } from "../../lib/utils";

type InputProps = ComponentProps<"input"> & { variant?: "default" | "plain" };

export function Input({
  className,
  type,
  variant = "default",
  ...props
}: InputProps) {
  return (
    <input
      type={type}
      data-slot="input"
      className={variant === "plain" ? className : cn("input", className)}
      {...props}
    />
  );
}
