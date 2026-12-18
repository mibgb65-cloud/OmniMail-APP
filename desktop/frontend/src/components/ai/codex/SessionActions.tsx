import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { SessionOperation } from "../../../state/useSessionActions";
import { useI18n, type TranslationKey } from "../../../i18n";
import type { AgentSession } from "../../../types/agent";
import { Button } from "../../ui/button";
import { Icon, type IconName } from "../../common/Icon";
import { positionActionMenu } from "../../common/popoverPosition";

type Action = {
  id: SessionOperation | "transcript";
  label: TranslationKey;
  icon: IconName;
};
export function SessionActions({
  item,
  anchor,
  busy,
  manageSession,
  onEdit,
  showHistory,
  onDismiss,
}: {
  item: AgentSession;
  anchor: HTMLButtonElement;
  busy: boolean;
  manageSession: (
    session: AgentSession,
    op: SessionOperation,
    title?: string,
  ) => Promise<boolean>;
  onEdit: (op: "rename" | "delete") => void;
  showHistory: () => void;
  onDismiss: () => void;
}) {
  const { t } = useI18n();
  const [working, setWorking] = useState(false);
  const menu = useRef<HTMLDivElement>(null);
  const extra: Action[] =
    item.engine === "codex" && item.remoteSessionId
      ? [
          ...(isWailsDesktop()
            ? [
                {
                  id: "transcript",
                  label: "codexUi.transcript",
                  icon: "documentText",
                } as const,
              ]
            : []),
          ...(!item.archived
            ? ([
                { id: "fork", label: "codexUi.fork", icon: "copy" },
                { id: "compact", label: "codexUi.compact", icon: "workspace" },
                { id: "archive", label: "codexUi.archive", icon: "archive" },
              ] as const)
            : []),
        ]
      : [];
  const actions: Action[] = [
    ...(!item.archived
      ? [{ id: "rename", label: "codexUi.rename", icon: "pencil" } as const]
      : []),
    ...extra,
    { id: "delete", label: "codexUi.deleteLocal", icon: "trash" },
  ];
  const rect = anchor.getBoundingClientRect();
  const location = positionActionMenu(
    rect.right - 220,
    rect.bottom + 4,
    220,
    actions.length,
  );
  useEffect(() => {
    menu.current
      ?.querySelector<HTMLButtonElement>("button:not(:disabled)")
      ?.focus({ preventScroll: true });
  }, []);
  const choose = async (action: Action) => {
    if (busy || working) return;
    if (action.id === "rename" || action.id === "delete") {
      onEdit(action.id);
      return;
    }
    if (action.id === "transcript") {
      showHistory();
      return;
    }
    setWorking(true);
    try {
      if (await manageSession(item, action.id, "")) onDismiss();
    } finally {
      setWorking(false);
    }
  };
  const navigate = (event: KeyboardEvent<HTMLDivElement>) => {
    const buttons = [
      ...menu.current!.querySelectorAll<HTMLButtonElement>(
        "button:not(:disabled)",
      ),
    ];
    const index = buttons.indexOf(document.activeElement as HTMLButtonElement);
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      buttons[
        (index + (event.key === "ArrowDown" ? 1 : -1) + buttons.length) %
          buttons.length
      ]?.focus();
    } else if (event.key === "Home") {
      event.preventDefault();
      buttons[0]?.focus();
    } else if (event.key === "End") {
      event.preventDefault();
      buttons.at(-1)?.focus();
    } else if (event.key === "Tab") {
      onDismiss();
    }
  };
  return (
    <div
      ref={menu}
      role="menu"
      aria-label={t("codexUi.sessionActions", { title: item.title })}
      className="agent-session-context-menu"
      style={{ ...location.style, width: 220 }}
      onKeyDown={navigate}
    >
      {working ? (
        <span role="status" className="agent-session-menu-working">
          {t("codexUi.processing")}
        </span>
      ) : (
        actions.map((action) => (
          <Button
            key={action.id}
            variant="plain"
            role="menuitem"
            disabled={busy}
            className={
              "agent-session-menuitem" +
              (action.id === "delete" ? " is-danger" : "")
            }
            onClick={() => void choose(action)}
          >
            <Icon name={action.icon} size={16} />
            <span>{t(action.label)}</span>
          </Button>
        ))
      )}
    </div>
  );
}
