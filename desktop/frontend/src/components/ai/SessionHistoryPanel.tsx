import { useEffect, useRef, type ReactNode } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { Input } from "../ui/input";

export function SessionHistoryPanel({
  archived,
  tasks,
  onSelectTasks,
  hasArchive,
  query,
  setQuery,
  onToggleArchive,
  children,
}: {
  archived: boolean;
  tasks: boolean;
  onSelectTasks: (active: boolean) => void;
  hasArchive: boolean;
  query: string;
  setQuery: (value: string) => void;
  onToggleArchive: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  const placeholder = t(tasks ? "automation.searchTasks" : "codexUi.search");
  const search = useRef<HTMLInputElement>(null);
  useEffect(() => {
    search.current?.focus({ preventScroll: true });
  }, [archived, tasks]);
  return (
    <>
      <div className="agent-session-pop-head">
        {archived ? (
          <strong>{t("codexUi.archived")}</strong>
        ) : (
          <div className="task-history-mode">
            <Button
              variant="ghost"
              size="sm"
              aria-pressed={!tasks}
              onClick={() => onSelectTasks(false)}
            >
              {t("codexUi.sessionHistoryTitle")}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              aria-pressed={tasks}
              onClick={() => onSelectTasks(true)}
            >
              {t("automation.title")}
            </Button>
          </div>
        )}
        {hasArchive && !tasks && (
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
          placeholder={placeholder}
          aria-label={placeholder}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "ArrowDown") {
              event.preventDefault();
              event.currentTarget
                .closest(".agent-session-popover")
                ?.querySelector<HTMLButtonElement>(
                  ".agent-session-item:not(:disabled),.agent-session-restore:not(:disabled),.task-heading",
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
