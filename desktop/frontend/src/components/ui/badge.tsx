import type { ComponentProps } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

export const badgeVariants = cva("pill", {
  variants: {
    variant: {
      default: "pill-neutral",
      accent: "pill-accent",
      blue: "pill-blue",
      ai: "pill-ai",
      alpha: "pill-alpha",
      success: "pill-success",
      warning: "pill-warning",
      destructive: "pill-danger",
      base: "",
    },
  },
  defaultVariants: { variant: "default" },
});

type BadgeProps = ComponentProps<"span"> &
  VariantProps<typeof badgeVariants> & { asChild?: boolean };

export function Badge({
  className,
  variant = "default",
  asChild,
  ...props
}: BadgeProps) {
  const Comp = asChild ? Slot : "span";
  return (
    <Comp
      data-slot="badge"
      data-variant={variant}
      className={cn(badgeVariants({ variant }), className)}
      {...props}
    />
  );
}
