import { useEffect, useRef, type ReactNode } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { Input } from "../ui/input";

export function SessionHistoryPanel({
  archived,
  hasArchive,
  query,
  setQuery,
  onToggleArchive,
  children,
}: {
  archived: boolean;
  hasArchive: boolean;
  query: string;
  setQuery: (value: string) => void;
  onToggleArchive: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  const search = useRef<HTMLInputElement>(null);
  useEffect(() => {
    search.current?.focus({ preventScroll: true });
  }, [archived]);
  return (
    <>
      <div className="agent-session-pop-head">
        <strong>
          {t(archived ? "codexUi.archived" : "codexUi.sessionHistoryTitle")}
        </strong>
        {hasArchive && (
          <Button
            variant="plain"
            className="agent-session-archive-filter"
            aria-pressed={archived}
            onClick={onToggleArchive}
          >
            <Icon name={archived ? "chevronLeft" : "archive"} size={15} />
            <span>{t(archived ? "codexUi.back" : "codexUi.archived")}</span>
          </Button>
        )}
      </div>
      <div className="agent-session-search-wrap">
        <Icon name="search" size={17} />
        <Input
          ref={search}
          variant="plain"
          className="agent-session-search"
          type="search"
          autoComplete="off"
          placeholder={t("codexUi.search")}
          aria-label={t("codexUi.search")}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "ArrowDown") {
              event.preventDefault();
              event.currentTarget
                .closest(".agent-session-popover")
                ?.querySelector<HTMLButtonElement>(
                  ".agent-session-item:not(:disabled),.agent-session-restore:not(:disabled)",
                )
                ?.focus();
            }
          }}
        />
      </div>
      {children}
    </>
  );
}
