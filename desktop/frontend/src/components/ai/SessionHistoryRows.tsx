import { type KeyboardEvent } from "react";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import type { AgentSession } from "../../types/agent";
import { useI18n, type TranslationKey } from "../../i18n";

function dayNumber(ms: number) {
  const d = new Date(ms);
  return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / 86400000;
}
function groupFor(ms: number): TranslationKey {
  if (!Number.isFinite(ms) || ms <= 0) return "codexUi.olderSessions";
  const days = dayNumber(Date.now()) - dayNumber(ms);
  if (days <= 0) return "calendar.today";
  if (days === 1) return "codexUi.yesterday";
  return days <= 7 ? "codexUi.recentSessions" : "codexUi.olderSessions";
}
export function SessionHistoryRows({
  sessions,
  activeSessionId,
  locked,
  onChoose,
  onRestore,
  onToggleActions,
  selectedActionId,
  showActions,
}: {
  sessions: AgentSession[];
  activeSessionId: string;
  locked: boolean;
  onChoose: (item: AgentSession) => void;
  onRestore: (item: AgentSession) => void;
  onToggleActions: (item: AgentSession, anchor: HTMLButtonElement) => void;
  selectedActionId: string;
  showActions: boolean;
}) {
  const { t, lang } = useI18n();
  const groups = new Map<TranslationKey, AgentSession[]>();
  for (const item of [...sessions].sort((a, b) => b.updatedAt - a.updatedAt)) {
    const key = groupFor(item.updatedAt);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key)!.push(item);
  }
  const formatTime = (ms: number) =>
    Number.isFinite(ms) && ms > 0 && !Number.isNaN(new Date(ms).getTime())
      ? new Intl.DateTimeFormat(lang, {
          dateStyle: "medium",
          timeStyle: "short",
        }).format(ms)
      : "";
  if (!sessions.length)
    return <div className="agent-session-empty">{t("codexUi.empty")}</div>;
  const navigate = (event: KeyboardEvent<HTMLDivElement>) => {
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    const buttons = [
      ...event.currentTarget.querySelectorAll<HTMLButtonElement>(
        ".agent-session-item:not(:disabled), .agent-session-restore:not(:disabled)",
      ),
    ];
    const index = buttons.indexOf(document.activeElement as HTMLButtonElement);
    const next =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? buttons.length - 1
          : (index + (event.key === "ArrowDown" ? 1 : -1) + buttons.length) %
            buttons.length;
    event.preventDefault();
    buttons[next]?.focus();
  };
  return (
    <div className="agent-session-list" role="list" onKeyDown={navigate}>
      {[...groups].map(([heading, items]) => (
        <section
          className="agent-session-group"
          key={heading}
          aria-label={t(heading)}
        >
          <h3>{t(heading)}</h3>
          {items.map((item) => (
            <div
              className="agent-session-row"
              data-active={item.id === activeSessionId}
              role="listitem"
              key={item.id}
            >
              {item.archived ? (
                <span
                  className="agent-session-title agent-session-archived-title"
                  title={item.title}
                >
                  {item.title}
                </span>
              ) : (
                <Button
                  variant="plain"
                  className="agent-session-item"
                  aria-current={
                    item.id === activeSessionId ? "true" : undefined
                  }
                  title={[item.title, formatTime(item.updatedAt)]
                    .filter(Boolean)
                    .join(" · ")}
                  disabled={locked}
                  onClick={() => onChoose(item)}
                >
                  <span className="agent-session-title">{item.title}</span>
                </Button>
              )}
              {item.archived && showActions && (
                <Button
                  variant="plain"
                  className="agent-session-restore"
                  disabled={locked}
                  aria-label={t("codexUi.restore") + " · " + item.title}
                  onClick={() => onRestore(item)}
                >
                  {t("codexUi.restore")}
                </Button>
              )}
              {showActions && (
                <Button
                  variant="plain"
                  className="agent-session-more"
                  aria-label={t("codexUi.sessionActions", {
                    title: item.title,
                  })}
                  aria-haspopup="menu"
                  aria-expanded={selectedActionId === item.id}
                  disabled={locked}
                  onClick={(event) =>
                    onToggleActions(item, event.currentTarget)
                  }
                >
                  <Icon name="more" size={17} />
                </Button>
              )}
            </div>
          ))}
        </section>
      ))}
    </div>
  );
}
