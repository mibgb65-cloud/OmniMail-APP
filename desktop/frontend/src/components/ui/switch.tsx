import type { ComponentProps } from "react";
import * as SwitchPrimitive from "@radix-ui/react-switch";
import { cn } from "../../lib/utils";

export function Switch({
  className,
  ...props
}: ComponentProps<typeof SwitchPrimitive.Root>) {
  return (
    <SwitchPrimitive.Root
      data-slot="switch"
      className={cn("switch-btn", className)}
      {...props}
    >
      <SwitchPrimitive.Thumb data-slot="switch-thumb" className="switch-knob" />
    </SwitchPrimitive.Root>
  );
}
