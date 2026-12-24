import { Skeleton } from "../../ui/skeleton";
import { useI18n } from "../../../i18n";
import { resolveReaderViewPhase } from "../../../state/mailListLoadingPolicy";
import { Icon } from "../../common/Icon";
import { ReaderZeroAccountGuide } from "./ReaderZeroAccountGuide";

const BODY_LINE_WIDTHS = ["96%", "91%", "84%", "62%"] as const;

export function ReaderSkeleton() {
  const { t } = useI18n();

  return (
    <div
      className="reader-skeleton-wrap"
      role="status"
      aria-live="polite"
      aria-label={t("mailList.readerLoadingAria")}
    >
      <div className="reader-skeleton-toolbar" aria-hidden="true">
        <div className="row" style={{ gap: 8 }}>
          <Skeleton style={{ width: 64, height: 28, borderRadius: 8 }} />
          <Skeleton style={{ width: 64, height: 28, borderRadius: 8 }} />
          <Skeleton style={{ width: 58, height: 28, borderRadius: 8 }} />
        </div>
        <Skeleton style={{ width: 78, height: 28, borderRadius: 8 }} />
      </div>

      <div className="reader-skeleton-content" aria-hidden="true">
        <div className="reader-skeleton-subject">
          <Skeleton style={{ width: "62%", height: 22, borderRadius: 6 }} />
          <Skeleton style={{ width: 68, height: 18, borderRadius: 999 }} />
        </div>

        <div className="reader-skeleton-card">
          <div className="reader-skeleton-sender">
            <Skeleton className="reader-skeleton-avatar" />
            <div className="reader-skeleton-sender-meta">
              <Skeleton style={{ width: 148, height: 13 }} />
              <Skeleton style={{ width: 210, height: 11 }} />
            </div>
            <Skeleton style={{ width: 58, height: 11 }} />
          </div>

          <div className="reader-skeleton-lines">
            {BODY_LINE_WIDTHS.map((width, idx) => (
              <Skeleton key={idx} style={{ width, height: 13 }} />
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export function ReaderEmptyOrSkeleton({
  accountCount,
  accountsHydrated = true,
  isInitialLoading,
}: {
  accountCount: number;
  accountsHydrated?: boolean;
  isInitialLoading: boolean;
}) {
  const { t } = useI18n();
  const phase = resolveReaderViewPhase({
    accountCount,
    accountsHydrated,
    isInitialLoading,
    hasSelectedMail: false,
  });

  return (
    <section
      className="panel-card mail-reader-pane sheet-pane mail-reading-sheet"
      aria-label={t("reader.ariaPane")}
    >
      {phase === "no-accounts" ? (
        <ReaderZeroAccountGuide />
      ) : phase === "loading" ? (
        <ReaderSkeleton />
      ) : (
        <div className="list-empty-state">
          <Icon name="mail" size={32} />
          <div style={{ fontWeight: 600, color: "var(--text-ink)" }}>
            {t("reader.noSelectionTitle")}
          </div>
        </div>
      )}
    </section>
  );
}
