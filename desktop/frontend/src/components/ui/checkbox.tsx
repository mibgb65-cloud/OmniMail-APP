import type { ComponentProps } from "react";
import * as CheckboxPrimitive from "@radix-ui/react-checkbox";
import { Icon } from "../common/Icon";
import { cn } from "../../lib/utils";

type CheckboxProps = Omit<
  ComponentProps<typeof CheckboxPrimitive.Root>,
  "defaultChecked" | "checked" | "asChild" | "children"
> & {
  checked: boolean | "indeterminate";
  size?: "sm" | "md";
};

export function Checkbox({
  checked,
  size = "md",
  className,
  ...props
}: CheckboxProps) {
  return (
    <CheckboxPrimitive.Root
      data-slot="checkbox"
      checked={checked}
      className={cn(
        "checkbox-box",
        size === "sm" && "sm",
        checked === true && "checked",
        checked === "indeterminate" && "mixed",
        className,
      )}
      {...props}
    >
      <CheckboxPrimitive.Indicator asChild>
        <span
          data-slot="checkbox-indicator"
          className="inline-flex items-center justify-center"
        >
          <Icon
            name={checked === "indeterminate" ? "minus" : "check"}
            size={size === "sm" ? 11 : 12}
          />
        </span>
      </CheckboxPrimitive.Indicator>
    </CheckboxPrimitive.Root>
  );
}
