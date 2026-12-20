import { useEffect, useState, useRef } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { ReplyTarget } from "../../../state/useReplyReminders";
import { parseBackendError } from "../../../services/backendClient";
import { ModalShell } from "../../common/ModalShell";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { Label } from "../../ui/label";
import { Input } from "../../ui/input";
import { reminderTime } from "./ReplyReminderButton";

export function ReplyReminderModal({ mail }: { mail: ReplyTarget }) {
  const { t, lang } = useI18n();
  const { workspace, replyReminders } = useApp();
  const existing = replyReminders.items.find((r) => r.mailId === mail.id);
  const [value, setValue] = useState(String(existing?.days ?? 3));
  const [base] = useState(() => new Date());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const active = useRef(true);
  useEffect(() => {
    active.current = true;
    return () => {
      active.current = false;
    };
  }, []);
  const days = Number(value);
  const valid = Number.isInteger(days) && days >= 1 && days <= 365;
  const due = new Date(base);
  due.setDate(due.getDate() + days);
  const close = () => workspace.setOverlay({ type: "none" });
  const apply = async (n: number) => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await replyReminders.save(mail, n);
      if (active.current) close();
    } catch (err) {
      if (active.current) setError(parseBackendError(err).message);
    } finally {
      if (active.current) setBusy(false);
    }
  };
  return (
    <ModalShell
      heading={t("mailWorkflow.reminder")}
      maxWidth={448}
      onClose={close}
      subtitle={[
        mail.senderName || mail.senderEmail,
        mail.subject || t("common.noSubject"),
      ]
        .filter(Boolean)
        .join(" · ")}
      cardClassName="reminder-modal"
      footer={
        <div className="reminder-footer">
          {existing && (
            <Button
              variant="ghost"
              disabled={busy}
              onClick={() => void apply(0)}
            >
              {t("mailWorkflow.cancel")}
            </Button>
          )}
          <Button variant="ghost" disabled={busy} onClick={close}>
            {t("common.cancel")}
          </Button>
          <Button disabled={busy || !valid} onClick={() => void apply(days)}>
            {t(existing ? "mailWorkflow.change" : "mailWorkflow.save")}
          </Button>
        </div>
      }
    >
      <div className="reminder-content">
        {existing && (
          <div className="reminder-current">
            {t(
              existing.dueAt <= base.getTime()
                ? "mailWorkflow.pastDue"
                : "mailWorkflow.current",
              {
                when: reminderTime(existing.dueAt, lang),
              },
            )}
          </div>
        )}
        <div
          className="reminder-presets"
          role="group"
          aria-label={t("mailWorkflow.reminder")}
        >
          {[1, 3, 7].map((count) => (
            <Button
              key={count}
              variant="plain"
              aria-pressed={days === count}
              onClick={() => setValue(String(count))}
            >
              {count === 1
                ? t("mailWorkflow.day")
                : t("mailWorkflow.days", { count })}
            </Button>
          ))}
        </div>
        <Label className="reminder-days">
          {t("mailWorkflow.custom")}
          <Input
            type="number"
            min={1}
            max={365}
            value={value}
            onChange={(e) => setValue(e.target.value)}
          />
        </Label>
        {valid ? (
          <div className="reminder-preview" role="status">
            <Icon name="bell" size={16} />
            {t("mailWorkflow.reminderAt", {
              when: reminderTime(due.getTime(), lang),
            })}
          </div>
        ) : (
          <span role="alert">{t("mailWorkflow.range")}</span>
        )}
        <span className="text-xs text-muted">
          {t("mailWorkflow.followupHint")}
        </span>
        {error && <span role="alert">{error}</span>}
      </div>
    </ModalShell>
  );
}
