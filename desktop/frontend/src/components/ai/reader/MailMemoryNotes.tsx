import { useI18n } from "../../../i18n";
import type { ChatMemory } from "../../../services/aiApi";

export function MailMemoryNotes({ memory }: { memory: ChatMemory }) {
  const { t } = useI18n();
  const labels: Record<string, string> = {
    decision: t("ai.memoryDecision"),
    constraint: t("ai.memoryConstraint"),
    pending: t("ai.memoryPending"),
  };
  return (
    <>
      {memory.localOnly && (
        <span role="status" className="text-xs text-muted">
          {t("ai.memoryFallback")}
        </span>
      )}
      {!!memory.notes?.length && (
        <div className="mail-memory-items">
          <strong>{t("ai.memoryNotes")}</strong>
          {memory.notes.map(({ kind, quote, turn, replaces }) => (
            <p key={turn}>
              <b>{labels[kind]}</b> {quote}
              <span className="mail-memory-source text-xs text-muted">
                {replaces
                  ? t("ai.memoryUpdate", { turn, previous: replaces })
                  : t("ai.memoryTurn", { turn })}
              </span>
            </p>
          ))}
        </div>
      )}
    </>
  );
}
