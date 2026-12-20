import type { ComponentProps } from "react";

export function Kbd({ className = "kbd", ...props }: ComponentProps<"kbd">) {
  return <kbd data-slot="kbd" className={className} {...props} />;
}
