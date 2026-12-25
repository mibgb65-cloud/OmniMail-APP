import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { aiApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { AiChatTurn } from "../../../types/workspace";
import { Button } from "../../ui/button";
import { AiMarkdown } from "../AiMarkdown";

export function MailChatHistory({
  mailId,
  chats,
  anchorBeforePrepend,
}: {
  mailId: string;
  chats: AiChatTurn[];
  anchorBeforePrepend: () => (() => void) | undefined;
}) {
  const { t } = useI18n();
  const { aiStore } = useApp();
  const [older, setOlder] = useState<AiChatTurn[]>([]);
  const [before, setBefore] = useState(0);
  const [status, setStatus] = useState<"idle" | "loading" | "error">("idle");
  const restore = useRef<(() => void) | undefined>(undefined);
  const remaining = (aiStore.history.archived[mailId] ?? 0) - older.length / 2;
  useLayoutEffect(() => {
    restore.current?.();
    restore.current = undefined;
  }, [older]);
  const load = async () => {
    setStatus("loading");
    try {
      const page = await aiApi.readChatArchive(
        mailId,
        before,
        aiStore.isSensitiveOverridden(mailId),
      );
      restore.current = anchorBeforePrepend();
      setOlder((previous) => [...page.turns, ...previous]);
      setBefore(page.before);
      setStatus("idle");
    } catch {
      setStatus("error");
    }
  };
  return (
    <>
      {remaining > 0 && (older.length === 0 || before > 0) && (
        <Button
          className="mail-chat-older"
          variant="ghost"
          size="sm"
          onClick={() => void load()}
          disabled={status === "loading"}
        >
          {status === "error"
            ? t("common.retry")
            : t("ai.previousChats", { count: remaining })}
        </Button>
      )}
      {[...older, ...chats].map((turn) => (
        <div key={turn.id} className={"ai-chat-bubble " + turn.role}>
          {turn.role === "assistant" ? (
            <AiMarkdown text={turn.content} />
          ) : (
            turn.content
          )}
        </div>
      ))}
    </>
  );
}
