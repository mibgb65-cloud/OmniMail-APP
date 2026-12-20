import { useRef, useState } from "react";
import { saveCalendarNote } from "../calendar/calendarStore";
import { useApp } from "../../state/AppContext";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Icon } from "../common/Icon";
import { DateTimePicker } from "../common/DateTimePicker";
import { CalendarNoteModal } from "../calendar/CalendarNoteModal";
import { dayKey, eventAnchorDate, newInvite } from "../calendar/calendarDates";

interface Props {
  accountId?: string;
  day: Date;
  onDay: (day: Date) => void;
  onAdded: (day: Date) => void;
}
export function TodoComposer({ accountId, day, onDay, onAdded }: Props) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const [title, setTitle] = useState("");
  const titleInput = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const [note, setNote] = useState<ComposeCalendarInput>();
  const added = (date: Date) => {
    setTitle("");
    setFailed(false);
    onAdded(date);
  };
  if (!accountId) return <p role="status">{t("calendar.todoNoAccount")}</p>;
  const submit = async () => {
    if (!title.trim() || busy) return;
    setBusy(true);
    setFailed(false);
    const startAtMs = Date.parse(dayKey(day));
    try {
      await saveCalendarNote(workspace.activeProfileId, accountId, {
        enabled: true,
        title: title.trim(),
        isAllDay: true,
        timezone: "UTC",
        startAtMs,
        endAtMs: startAtMs + 86400000,
      });
      added(day);
    } catch {
      setFailed(true);
    } finally {
      setBusy(false);
      requestAnimationFrame(() =>
        titleInput.current?.focus({ preventScroll: true }),
      );
    }
  };
  return (
    <>
      <form
        className="todo-compose"
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
      >
        <Icon name="plus" size={18} />
        <Input
          ref={titleInput}
          className="todo-title-input"
          variant="plain"
          value={title}
          maxLength={180}
          aria-label={t("calendar.todoNew")}
          placeholder={t("calendar.todoPlaceholder")}
          onChange={(e) => {
            setTitle(e.target.value);
            setFailed(false);
          }}
          disabled={busy}
        />
        <DateTimePicker
          mode="date"
          value={dayKey(day)}
          onChange={(v) => onDay(new Date(v + "T12:00"))}
          ariaLabel={t("calendar.todoWhen")}
        />
        <Button
          variant="icon"
          aria-label={t("calendar.todoMore")}
          title={t("calendar.todoMore")}
          disabled={busy}
          onClick={() => setNote({ ...newInvite(day), title })}
        >
          <Icon name="clock" size={16} />
        </Button>
        <Button type="submit" disabled={busy || !title.trim()}>
          {t("calendar.todoNew")}
        </Button>
      </form>
      {failed && (
        <p className="settings-form-error" role="alert">
          {t("calendar.todoFailed")}
        </p>
      )}
      <CalendarNoteModal
        note={note}
        accountId={accountId}
        onChange={setNote}
        onClose={() => setNote(undefined)}
        onSaved={(saved) => added(eventAnchorDate(saved))}
      />
    </>
  );
}
