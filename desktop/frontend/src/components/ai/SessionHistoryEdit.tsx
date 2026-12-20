import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import type { AgentSession } from "../../types/agent";
import type { SessionOperation } from "../../state/useSessionActions";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";

export function SessionHistoryEdit({
  item,
  operation,
  busy,
  manageSession,
  onBack,
  onDone,
}: {
  item: AgentSession;
  operation: "rename" | "delete";
  busy: boolean;
  manageSession: (
    item: AgentSession,
    operation: SessionOperation,
    title?: string,
  ) => Promise<boolean>;
  onBack: () => void;
  onDone: () => void;
}) {
  const { t } = useI18n();
  const [title, setTitle] = useState(item.title);
  const [saving, setSaving] = useState(false);
  const cancel = useRef<HTMLButtonElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const submitting = useRef(false);
  useEffect(() => {
    if (operation === "rename") {
      input.current?.focus({ preventScroll: true });
      input.current?.select();
    } else cancel.current?.focus({ preventScroll: true });
  }, [operation]);
  const submit = async () => {
    if (busy || submitting.current || (operation === "rename" && !title.trim()))
      return;
    submitting.current = true;
    setSaving(true);
    try {
      if (
        await manageSession(
          item,
          operation,
          operation === "rename" ? title.trim() : "",
        )
      )
        onDone();
    } finally {
      submitting.current = false;
      setSaving(false);
    }
  };
  return (
    <form
      className="agent-session-edit"
      onSubmit={(event) => {
        event.preventDefault();
        void submit();
      }}
    >
      <h3>
        {t(operation === "rename" ? "codexUi.rename" : "codexUi.deleteLocal")}
      </h3>
      {operation === "rename" ? (
        <Label className="agent-session-edit-label">
          {t("codexUi.conversationName")}
          <Input
            ref={input}
            maxLength={100}
            aria-label={t("codexUi.rename")}
            value={title}
            disabled={saving}
            onChange={(event) => setTitle(event.target.value)}
          />
        </Label>
      ) : (
        <>
          <p>{t("codexUi.deleteLocalHint")}</p>
          <strong className="agent-session-edit-subject">{item.title}</strong>
        </>
      )}
      <div className="agent-session-edit-actions">
        <Button
          ref={cancel}
          variant="ghost"
          size="sm"
          disabled={saving}
          onClick={onBack}
        >
          {t("codexUi.cancel")}
        </Button>
        <Button
          variant={operation === "delete" ? "destructive" : "default"}
          size="sm"
          type="submit"
          disabled={busy || saving || (operation === "rename" && !title.trim())}
        >
          {saving
            ? t("codexUi.processing")
            : t(
                operation === "rename" ? "codexUi.save" : "codexUi.deleteLocal",
              )}
        </Button>
      </div>
    </form>
  );
}
