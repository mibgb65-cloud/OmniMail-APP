import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { aiApi } from "../../../services/backendClient";
import type { ChatMemory } from "../../../services/aiApi";
import { useApp } from "../../../state/AppContext";
import { MailMemoryNotes } from "./MailMemoryNotes";

export function MailMemoryPreview({
  mailId,
  question,
}: {
  mailId: string;
  question: string;
}) {
  const { aiStore, workspace } = useApp();
  const { t } = useI18n();
  const { settings } = workspace;
  const override = aiStore.isSensitiveOverridden(mailId);
  const [preview, setPreview] = useState<{
    settings: typeof settings;
    data: ChatMemory | null;
  }>();
  const memory = preview?.settings === settings ? preview.data : undefined;
  useEffect(() => {
    let current = true;
    const timer = window.setTimeout(() => {
      void aiApi.previewChatMemory(mailId, question, override).then(
        (value) => {
          if (current) setPreview({ settings, data: value });
        },
        () => {
          if (current) setPreview({ settings, data: null });
        },
      );
    }, 200);
    return () => {
      current = false;
      window.clearTimeout(timer);
    };
  }, [mailId, question, override, settings]);
  if (memory === undefined)
    return <span role="status">{t("ai.memoryLoading")}</span>;
  if (!memory) return <span role="alert">{t("ai.memoryFailed")}</span>;
  if (!memory.total) return <span>{t("ai.memoryEmpty")}</span>;
  return (
    <>
      <MailMemoryNotes memory={memory} />
      {memory.summary && (
        <div className="mail-memory-items">
          <strong>
            {t("ai.memorySummary", { count: memory.through ?? 0 })}
          </strong>
          <p>{memory.summary}</p>
        </div>
      )}
      <MemoryTurns
        title={t("ai.memoryLastRecall")}
        turns={memory.lastRecall ?? []}
      />
      {(memory.needsLookup ||
        memory.total > (memory.recent?.length ?? 0) / 2) && (
        <span className="text-xs text-muted">{t("ai.memorySemanticHint")}</span>
      )}
      {!!memory.highlights?.length && (
        <div className="mail-memory-items">
          <strong>{t("ai.memoryHighlights")}</strong>
          {memory.highlights.map((text) => (
            <p key={text}>{text}</p>
          ))}
        </div>
      )}
      <MemoryTurns title={t("ai.memoryRelated")} turns={memory.related} />
      <MemoryTurns title={t("ai.memoryRecent")} turns={memory.recent} />
    </>
  );
}

function MemoryTurns({
  title,
  turns,
}: {
  title: string;
  turns: ChatMemory["recent"];
}) {
  const { t } = useI18n();
  if (!turns?.length) return null;
  return (
    <details className="mail-memory-items">
      <summary>
        {title} · {turns.length / 2}
      </summary>
      {turns.map((turn) => (
        <p key={turn.id}>
          <b>
            {t(turn.role === "user" ? "ai.memoryQuestion" : "ai.memoryAnswer")}
          </b>{" "}
          {turn.content}
        </p>
      ))}
    </details>
  );
}
