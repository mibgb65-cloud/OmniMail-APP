import type { ComponentProps } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

export const buttonVariants = cva("", {
  variants: {
    variant: {
      default: "btn btn-primary",
      secondary: "btn btn-secondary",
      ghost: "btn btn-ghost",
      ai: "btn btn-ai",
      destructive: "btn btn-danger",
      dangerSoft: "btn btn-danger-soft",
      base: "btn",
      icon: "icon-btn",
      iconCompact: "btn-icon",
      iconOutline: "icon-btn icon-btn-bordered",
      plain: "",
    },
    size: { default: "", sm: "btn-sm" },
  },
  defaultVariants: { variant: "default", size: "default" },
});

type ButtonProps = ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & { asChild?: boolean };

export function Button({
  className,
  variant = "default",
  size = "default",
  asChild,
  type,
  ...props
}: ButtonProps) {
  const Comp = asChild ? Slot : "button";
  return (
    <Comp
      data-slot="button"
      data-variant={variant}
      data-size={size}
      type={asChild ? type : (type ?? "button")}
      className={
        variant === "plain"
          ? className
          : cn(buttonVariants({ variant, size }), className)
      }
      {...props}
    />
  );
}
