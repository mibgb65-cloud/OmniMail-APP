import type { CalendarEvent } from "../../calendar/calendarEvents";
import type { ContactItem } from "../../../types/workspace";
import { useEffect } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { Button } from "../../ui/button";
import { referenceKey, type ReferenceOption } from "./targets";

export function AddToConversation({
  item,
  compact = false,
  activeWindow,
  onAdded,
}: {
  item: ReferenceOption;
  compact?: boolean;
  activeWindow?: string;
  onAdded?: () => void;
}) {
  const { agentStore } = useApp();
  const { t } = useI18n();
  const refs = agentStore?.references;
  const register = agentStore?.windowSource?.register;
  const { id, kind, accountId, label: sourceLabel } = item;
  useEffect(() => {
    if (activeWindow && id && register)
      return register(activeWindow, {
        kind,
        id,
        label: sourceLabel,
        accountId,
      });
  }, [register, activeWindow, kind, id, accountId, sourceLabel]);
  if (!refs || !item.id) return null;
  const added = refs.selected.some(
    (x) => referenceKey(x) === referenceKey(item),
  );
  const label = t(added ? "collab.added" : "collab.add");
  return (
    <Tooltip label={label} placement={kind === "attachment" ? "top" : "bottom"}>
      <Button
        variant="plain"
        className="agent-add-reference"
        data-compact={compact}
        data-added={added}
        aria-label={label + " · " + item.label}
        onClick={(e) => {
          e.stopPropagation();
          if (refs.add(item, true)) onAdded?.();
        }}
      >
        <Icon
          name={added ? "check" : "chatBubble"}
          size={kind === "attachment" ? 15 : 14}
        />
        {!compact && <span>{label}</span>}
      </Button>
    </Tooltip>
  );
}

export function LinkedMailReference({
  kind,
  id,
  label,
  accountId,
}: {
  kind: "muse" | "workbuddy";
  id: string;
  label: string;
  accountId?: string;
}) {
  return (
    <AddToConversation
      activeWindow={kind}
      item={{ kind, id, label, accountId }}
    />
  );
}

export function AddEventToConversation({
  event,
  todo = false,
}: {
  event: CalendarEvent;
  todo?: boolean;
}) {
  return (
    <AddToConversation
      compact
      activeWindow={todo ? undefined : "calendar"}
      item={{
        kind: todo ? "todo" : "calendar",
        id: event.uid,
        accountId: event.accountId,
        label: event.title,
      }}
    />
  );
}

export function AddContactToConversation({
  contact,
  closing,
  onAdded,
}: {
  contact: ContactItem;
  closing: boolean;
  onAdded?: () => void;
}) {
  return (
    <AddToConversation
      compact
      activeWindow={closing ? undefined : "contacts"}
      item={{
        kind: "contact",
        id: contact.id,
        label: contact.name || contact.email,
      }}
      onAdded={onAdded}
    />
  );
}
