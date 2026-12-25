import { Button } from "../ui/button";
import { useEffect, useState, type CSSProperties } from "react";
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

function SendCountdown({ deadline }: { deadline: number }) {
  const { t } = useI18n();
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 250);
    return () => window.clearInterval(timer);
  }, []);
  return t("toasts.sendCountdown", {
    seconds: Math.max(0, Math.ceil((deadline - now) / 1000)),
  });
}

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
          data-send-window={toast.sendWindow ? "true" : undefined}
          onMouseEnter={() => !toast.sendWindow && onPause?.(toast.id)}
          onMouseLeave={() => !toast.sendWindow && onResume?.(toast.id)}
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
                {(toast.detail || toast.sendWindow) && (
                  <div
                    className="truncate"
                    style={{ fontSize: 11.5, color: "var(--text-secondary)" }}
                  >
                    {toast.sendWindow ? (
                      <SendCountdown deadline={toast.sendWindow.deadline} />
                    ) : (
                      toast.detail
                    )}
                  </div>
                )}
              </div>
            </div>

            <div className="row" style={{ gap: 6, flexShrink: 0 }}>
              {toast.actionLabel && toast.onAction && (
                <Button
                  size="sm"
                  variant={toast.sendWindow ? "secondary" : "default"}
                  disabled={toast.exiting}
                  onClick={() => {
                    toast.onAction?.();
                    onDismiss(toast.id);
                  }}
                >
                  {toast.actionLabel}
                </Button>
              )}
              {toast.sendWindow && (
                <Button
                  size="sm"
                  disabled={toast.exiting}
                  onClick={() => {
                    toast.sendWindow?.sendNow();
                    onDismiss(toast.id);
                  }}
                >
                  {t("chat.sendNowBtn")}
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
