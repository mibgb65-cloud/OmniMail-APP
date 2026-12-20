import type { ComponentProps } from "react";
import { cn } from "../../lib/utils";

// 由工作台管理浮层栈、退出动画和 Escape，遮罩只响应直接点击。
type OverlayProps = ComponentProps<"div"> & { onDismiss: () => void };

export function DialogOverlay({
  className,
  onDismiss,
  ...props
}: OverlayProps) {
  return (
    <div
      data-slot="dialog-overlay"
      className={cn("modal-backdrop", className)}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onDismiss();
      }}
      {...props}
    />
  );
}

export function DialogContent({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-content"
      className={cn("modal-card", className)}
      role="dialog"
      aria-modal="true"
      {...props}
    />
  );
}

export function DialogHeader({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-header"
      className={cn("modal-header", className)}
      {...props}
    />
  );
}

export function DialogTitle({ className, ...props }: ComponentProps<"h2">) {
  return (
    <h2
      data-slot="dialog-title"
      className={cn("modal-title", className)}
      {...props}
    />
  );
}

export function DialogFooter({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-footer"
      className={cn("modal-footer", className)}
      {...props}
    />
  );
}
