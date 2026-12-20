import { useState } from "react";
import { setCalendarCompleted } from "../calendar/calendarStore";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { CalendarEvent } from "../calendar/calendarEvents";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { canComplete } from "./todoModel";

export function TodoCheck({
  event,
  withLabel = false,
}: {
  event: CalendarEvent;
  withLabel?: boolean;
}) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const [pending, setPending] = useState(false);
  if (!canComplete(event)) return null;
  const done = Boolean(event.completedAtMs);
  const label = t(done ? "calendar.todoRestore" : "calendar.todoComplete", {
    title: event.title,
  });
  const toggle = async () => {
    if (pending) return;
    setPending(true);
    try {
      await setCalendarCompleted(workspace.activeProfileId, event, !done);
    } catch {
      toastStore.pushToast({ tone: "danger", title: t("calendar.todoFailed") });
    } finally {
      setPending(false);
    }
  };
  return (
    <Button
      variant="plain"
      className="todo-check"
      role="checkbox"
      aria-checked={done}
      aria-label={label}
      title={label}
      disabled={pending}
      onClick={() => void toggle()}
    >
      <span className="todo-circle">
        {done && <Icon name="check" size={13} />}
      </span>
      {withLabel && (
        <span>{t(done ? "calendar.todoDone" : "calendar.todoOpen")}</span>
      )}
    </Button>
  );
}
