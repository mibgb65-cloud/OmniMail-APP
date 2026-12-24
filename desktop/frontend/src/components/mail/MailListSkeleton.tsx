import { Skeleton } from "../ui/skeleton";
import type { CSSProperties } from "react";
import { useI18n } from "../../i18n";

const SKELETON_ROWS = [
  { sender: 106, subject: "78%", snippet: "92%", opacity: 1 },
  { sender: 84, subject: "86%", snippet: "84%", opacity: 1 },
  { sender: 118, subject: "72%", snippet: "94%", opacity: 1 },
  { sender: 92, subject: "82%", snippet: "86%", opacity: 0.92 },
  { sender: 76, subject: "68%", snippet: "82%", opacity: 0.78 },
  { sender: 110, subject: "76%", snippet: "90%", opacity: 0.62 },
] as const;

export function MailListSkeleton({ compact }: { compact: boolean }) {
  const { t } = useI18n();

  return (
    <div
      className="mail-list-skeleton-wrap"
      role="status"
      aria-live="polite"
      aria-label={t("mailList.loadingListAria")}
    >
      {!compact && (
        <div className="list-group-head" aria-hidden="true">
          <Skeleton style={{ width: 92, height: 11 }} />
          <Skeleton style={{ width: 54, height: 11 }} />
        </div>
      )}
      {SKELETON_ROWS.map((row, idx) => (
        <div
          key={idx}
          className="mail-card mail-message-row mail-list-skel-card"
          style={{ opacity: row.opacity } as CSSProperties}
          aria-hidden="true"
        >
          <Skeleton className="mail-skel-dot" />
          <Skeleton className="mail-card-avatar" />
          <div className="mail-card-content">
            <div className="mail-card-top">
              <Skeleton
                style={{ width: row.sender, maxWidth: "60%", height: 13 }}
              />
              <Skeleton style={{ width: 36, height: 11 }} />
            </div>
            <div className="mail-skel-line-row">
              <Skeleton style={{ width: row.subject, height: 13 }} />
            </div>
            {!compact && (
              <div className="mail-skel-line-row">
                <Skeleton style={{ width: row.snippet, height: 12 }} />
              </div>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}
