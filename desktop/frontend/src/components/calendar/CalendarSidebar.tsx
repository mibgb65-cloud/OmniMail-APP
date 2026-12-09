import { useMemo, useState, type CSSProperties } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { CalendarMiniMonth } from "./CalendarMiniMonth";
import { CalendarPendingQueue } from "./CalendarPendingQueue";
import { dayKey, newInvite } from "./calendarDates";
import { eventsOnDay, type CalendarEvent } from "./calendarEvents";
import {
  buildCalendarLayers,
  partitionAccountLayers,
  type CalendarLayerItem,
} from "./calendarSources";

export function CalendarSidebar({
  day,
  onDay,
  items,
  visible,
  hidden,
  onHidden,
  onSelect,
  canCreateLocal,
  onOpenLocalNote,
}: {
  day: Date;
  onDay: (day: Date) => void;
  items: CalendarEvent[];
  visible: CalendarEvent[];
  hidden: string[];
  onHidden: (next: string[]) => void;
  onSelect: (key: string) => void;
  canCreateLocal: boolean;
  onOpenLocalNote: () => void;
}) {
  const { workspace, composeStore } = useApp();
  const { t, lang } = useI18n();
  const [accountsExpanded, setAccountsExpanded] = useState(false);

  const pending = visible.filter(
    (ev) => ev.rsvp === "pending" && ev.method === "REQUEST" && ev.messageId,
  );

  const eventDaySet = useMemo(() => {
    const days = new Set<string>();
    const monthDays = Array.from(
      { length: 42 },
      (_, idx) => new Date(day.getFullYear(), day.getMonth(), idx - 6),
    );
    for (const d of monthDays) {
      if (eventsOnDay(visible, d).length > 0) days.add(dayKey(d));
    }
    return days;
  }, [day, visible]);

  const { accountLayers, specialLayers } = useMemo(
    () =>
      buildCalendarLayers(
        workspace.accounts,
        items,
        lang,
        t("calendar.aiSource"),
        t("calendar.manualSource"),
      ),
    [items, lang, t, workspace.accounts],
  );

  const { visibleAccounts, collapsedCount } = partitionAccountLayers(
    accountLayers,
    hidden,
    accountsExpanded,
  );

  const toggleLayer = (id: string) =>
    onHidden(
      hidden.includes(id) ? hidden.filter((x) => x !== id) : [...hidden, id],
    );

  const renderLayerRow = (layer: CalendarLayerItem) => {
    const checked = !hidden.includes(layer.id);
    return (
      <Tooltip key={layer.id} label={layer.tooltip} placement="right">
        <button
          type="button"
          role="checkbox"
          aria-checked={checked}
          aria-label={layer.label}
          className="cal-source-row"
          data-checked={checked}
          style={{ "--layer-swatch": layer.swatch } as CSSProperties}
          onClick={() => toggleLayer(layer.id)}
        >
          <span className="cal-source-swatch" aria-hidden="true">
            {checked && <Icon name="check" size={10} />}
          </span>
          <span className="cal-source-label truncate">{layer.label}</span>
          <span className="cal-source-count" data-nonzero={layer.count > 0}>
            {layer.count}
          </span>
        </button>
      </Tooltip>
    );
  };

  return (
    <aside className="panel-card cal-side">
      <CalendarMiniMonth
        day={day}
        eventDaySet={eventDaySet}
        canCreateLocal={canCreateLocal}
        onPick={onDay}
        onNewInvite={() =>
          composeStore.openNewCompose(undefined, undefined, newInvite(day))
        }
        onNewLocal={onOpenLocalNote}
      />

      <FadeScroll className="cal-side-scroll" label={t("calendar.layers")}>
        <section className="cal-side-section">
          <div className="cal-row cal-section-head">
            <strong>{t("calendar.layers")}</strong>
            {hidden.length > 0 && (
              <button
                type="button"
                className="cal-link-action"
                onClick={() => onHidden([])}
              >
                {t("calendar.allSources")}
              </button>
            )}
          </div>
          <div className="cal-source-list">
            {visibleAccounts.map(renderLayerRow)}
            {(collapsedCount > 0 || accountsExpanded) &&
              accountLayers.length > 4 && (
                <button
                  type="button"
                  className="cal-expand-accounts-btn"
                  aria-expanded={accountsExpanded}
                  onClick={() => setAccountsExpanded((prev) => !prev)}
                >
                  <span>
                    {accountsExpanded
                      ? t("calendar.collapseAccounts")
                      : t("calendar.expandAccounts", {
                          count: collapsedCount,
                        })}
                  </span>
                  <Icon
                    name="chevronDown"
                    size={12}
                    className={`cal-expand-chevron${accountsExpanded ? " is-open" : ""}`}
                  />
                </button>
              )}
          </div>
          {specialLayers.length > 0 && (
            <div
              className={`cal-source-list cal-special-layer-list${accountLayers.length > 0 ? " has-divider" : ""}`}
            >
              {specialLayers.map(renderLayerRow)}
            </div>
          )}
        </section>

        <CalendarPendingQueue
          pending={pending}
          accounts={workspace.accounts}
          onSelect={onSelect}
        />
      </FadeScroll>

      <footer className="cal-row cal-side-foot">
        <span className="truncate">{t("calendar.footerSync")}</span>
        <code>{t("calendar.footerStorage")}</code>
      </footer>
    </aside>
  );
}
