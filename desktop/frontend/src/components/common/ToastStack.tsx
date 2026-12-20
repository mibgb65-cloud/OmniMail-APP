import { Button } from "../ui/button";
import type { CSSProperties } from "react";
import { useI18n } from "../../i18n";
import type { ToastNotice } from "../../types/ui";
import { Icon } from "./Icon";

interface ToastStackProps {
  toasts: ToastNotice[];
  onDismiss: (id: string) => void;
  onPause?: (id: string) => void;
  onResume?: (id: string) => void;
}

const DOT_COLORS: Record<ToastNotice["tone"], string> = {
  success: "var(--status-success)",
  info: "var(--brand-accent)",
  warning: "var(--status-warning)",
  danger: "var(--status-danger)",
};

export function ToastStack({
  toasts,
  onDismiss,
  onPause,
  onResume,
}: ToastStackProps) {
  const { t } = useI18n();
  if (toasts.length === 0) return null;

  return (
    <div className="toast-stack" aria-live="polite">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          data-exiting={toast.exiting ? "true" : "false"}
          className="toast-item"
          onMouseEnter={() => onPause?.(toast.id)}
          onMouseLeave={() => onResume?.(toast.id)}
        >
          <div className="row-between" style={{ gap: 12 }}>
            <div className="row" style={{ gap: 9, minWidth: 0, flex: 1 }}>
              <span
                style={{
                  width: 8,
                  height: 8,
                  borderRadius: "50%",
                  background: DOT_COLORS[toast.tone],
                  flexShrink: 0,
                }}
              />
              <div style={{ minWidth: 0 }}>
                <div className="truncate" style={{ fontWeight: 600 }}>
                  {toast.title}
                </div>
                {toast.detail && (
                  <div
                    className="truncate"
                    style={{ fontSize: 11.5, color: "var(--text-secondary)" }}
                  >
                    {toast.detail}
                  </div>
                )}
              </div>
            </div>

            <div className="row" style={{ gap: 6, flexShrink: 0 }}>
              {toast.actionLabel && toast.onAction && (
                <Button
                  size="sm"
                  onClick={() => {
                    toast.onAction?.();
                    onDismiss(toast.id);
                  }}
                >
                  {toast.actionLabel}
                </Button>
              )}
              <Button
                variant="icon"
                style={{ width: 24, height: 24 }}
                onClick={() => onDismiss(toast.id)}
                aria-label={t("common.dismissNotice")}
              >
                <Icon name="x" size={13} />
              </Button>
            </div>
          </div>

          {toast.actionLabel && (
            <div className="toast-progress-track">
              <div
                className="toast-progress-bar"
                style={
                  {
                    "--toast-dur": `${toast.durationMs ?? 5000}ms`,
                  } as CSSProperties
                }
              />
            </div>
          )}
        </div>
      ))}
    </div>
  );
}
