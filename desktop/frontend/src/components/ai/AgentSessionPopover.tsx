import { useCallback, useId, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import type { AgentSession } from "../../types/agent";
import type { SessionOperation } from "../../state/useSessionActions";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import {
  computePopoverGeometry,
  type PopoverGeometry,
} from "../common/popoverPosition";
import {
  SessionHistoryPopoverContent,
  type HistoryView,
} from "./SessionHistoryPopoverContent";
import { useSessionHistoryDismiss } from "./useSessionHistoryDismiss";

type ActionState = { id: string; anchor: HTMLButtonElement };
export function AgentSessionPopover({
  locked = false,
  loading = false,
  manageSession,
  sessions,
  activeSessionId,
  onSelectSession,
}: {
  locked?: boolean;
  loading?: boolean;
  manageSession?: (
    session: AgentSession,
    operation: SessionOperation,
    title?: string,
  ) => Promise<boolean>;
  sessions: AgentSession[];
  activeSessionId: string;
  onSelectSession: (id: string) => void;
}) {
  const { t } = useI18n();
  const popoverId = useId();
  const [archived, setArchived] = useState(false);
  const [query, setQuery] = useState("");
  const [view, setView] = useState<HistoryView | null>(null);
  const [action, setAction] = useState<ActionState | null>(null);
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const trigger = useRef<HTMLButtonElement | null>(null);
  const panel = useRef<HTMLDivElement | null>(null);
  const current = sessions.find((item) => item.id === view?.id);
  const selected = sessions.find((item) => item.id === action?.id);
  const close = useCallback(() => {
    setAction(null);
    setView(null);
    setArchived(false);
    setQuery("");
    setGeo(null);
  }, []);
  if (loading && geo) close();
  const goBack = () => {
    setView(null);
    setAction(null);
  };
  const escape = () => {
    if (action) {
      const anchor = action.anchor;
      setAction(null);
      anchor.focus({ preventScroll: true });
    } else if (view) goBack();
    else {
      close();
      trigger.current?.focus({ preventScroll: true });
    }
  };
  useSessionHistoryDismiss({
    open: !!geo,
    trigger,
    panel,
    close,
    onEscape: escape,
    onScroll: () => setAction(null),
  });
  const toggle = () => {
    if (geo) {
      close();
      return;
    }
    if (!trigger.current) return;
    const bounds = trigger.current
      .closest(".agent-copilot-pane")
      ?.getBoundingClientRect();
    const width = Math.min(360, (bounds?.width ?? window.innerWidth) - 20);
    const placement = computePopoverGeometry(
      trigger.current,
      400,
      width,
      Math.min(500, (bounds?.height ?? 600) - 70),
    );
    setGeo({
      ...placement,
      width,
      left: Math.max(
        10,
        Math.min(
          bounds ? bounds.right - width - 10 : placement.left,
          window.innerWidth - width - 10,
        ),
      ),
    });
  };
  const operate = async (
    item: AgentSession,
    operation: SessionOperation,
    title = "",
  ) => {
    const result = await manageSession?.(item, operation, title);
    if (result && (operation === "fork" || operation === "restore")) close();
    return !!result;
  };
  return (
    <>
      <Tooltip label={t("agentCopilot.historyBtnAria")}>
        <Button
          variant="iconCompact"
          disabled={loading}
          ref={trigger}
          className="agent-hdr-icon-btn"
          aria-label={t("agentCopilot.historyBtnAria")}
          aria-expanded={!!geo}
          aria-controls={geo ? popoverId : undefined}
          onClick={toggle}
        >
          <Icon name="history" size={18} />
        </Button>
      </Tooltip>
      {geo &&
        createPortal(
          <div
            ref={panel}
            id={popoverId}
            role="dialog"
            aria-label={t("codexUi.sessionHistoryTitle")}
            className="agent-session-popover"
            style={{
              left: geo.left,
              top: geo.top,
              bottom: geo.bottom,
              width: geo.width,
              maxHeight: geo.maxHeight,
            }}
          >
            <SessionHistoryPopoverContent
              close={close}
              current={current}
              selected={selected}
              view={view}
              action={action}
              sessions={sessions}
              activeSessionId={activeSessionId}
              archived={archived}
              query={query}
              locked={locked}
              manageSession={manageSession}
              onBack={goBack}
              onEdit={(operation) => {
                if (selected) setView({ id: selected.id, operation });
                setAction(null);
              }}
              onDismissAction={() => setAction(null)}
              onQueryChange={setQuery}
              onToggleArchived={() => {
                setQuery("");
                setArchived((value) => !value);
              }}
              onChoose={(item) => {
                onSelectSession(item.id);
                close();
              }}
              onRestore={(item) => void operate(item, "restore")}
              onToggleAction={(item, anchor) =>
                setAction((value) =>
                  value?.id === item.id ? null : { id: item.id, anchor },
                )
              }
              onOpenHistory={() => {
                if (selected)
                  setView({ id: selected.id, operation: "transcript" });
                setAction(null);
              }}
            />
          </div>,
          document.body,
        )}
    </>
  );
}
