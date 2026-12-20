import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";

export function ChatStreamOlderBar({
  hasMoreOlder,
  loadingOlder,
  loadedCount,
  totalCount,
  isFiltering,
  onLoadOlder,
  canFoldHistory,
  historyExpanded,
  archivedSubject,
  archivedCount,
  onToggleHistory,
}: {
  hasMoreOlder: boolean;
  loadingOlder: boolean;
  loadedCount: number;
  totalCount: number;
  isFiltering: boolean;
  onLoadOlder: () => void;
  canFoldHistory: boolean;
  historyExpanded: boolean;
  archivedSubject: string;
  archivedCount: number;
  onToggleHistory: () => void;
}) {
  const { t } = useI18n();
  const resolvedTotal = Math.max(totalCount, loadedCount);

  return (
    <>
      {hasMoreOlder && (
        <div className="chat-load-older-wrap">
          <Button
            variant="plain"
            className="chat-load-older-btn"
            disabled={loadingOlder}
            onClick={onLoadOlder}
          >
            <Icon
              name={loadingOlder ? "refresh" : "clock"}
              size={12}
              className={loadingOlder ? "spin-slow" : undefined}
            />
            <span>
              {loadingOlder
                ? t("chat.loadingOlderMessages")
                : t("chat.loadOlderMessages", {
                    loaded: loadedCount,
                    total: resolvedTotal,
                  })}
            </span>
          </Button>
          {isFiltering && (
            <p className="chat-load-older-hint">
              {t("chat.searchLoadedOnlyHint")}
            </p>
          )}
        </div>
      )}

      {canFoldHistory && (
        <div className="chat-archive-fold-bar">
          <span className="row truncate" style={{ gap: 6 }}>
            <Icon name="archive" size={13} />
            <span className="truncate">
              {t("chat.archivedHistorySummary", {
                subject: archivedSubject,
                count: archivedCount,
              })}
            </span>
          </span>
          <Button
            variant="plain"
            className="chat-archive-fold-link"
            onClick={onToggleHistory}
          >
            {historyExpanded
              ? t("chat.collapseHistoryBtn")
              : t("chat.expandHistoryBtn")}
          </Button>
        </div>
      )}
    </>
  );
}
