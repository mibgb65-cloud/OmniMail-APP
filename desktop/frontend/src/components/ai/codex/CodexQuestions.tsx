import { useState } from "react";
import { AnswerCodex } from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import type { CodexProgress } from "../../../types/agent";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
export function CodexQuestions({
  progress,
  turnId,
}: {
  progress: CodexProgress;
  turnId: string;
}) {
  const { t } = useI18n();
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const questions = progress.questions ?? [];
  const submit = async (skip = false) => {
    setBusy(true);
    setError(false);
    try {
      await AnswerCodex(turnId, progress.requestId!, skip ? {} : answers);
    } catch {
      setError(true);
      setBusy(false);
    }
  };
  return (
    <div className="codex-questions">
      {questions.map((q) => (
        <div
          key={q.id}
          className="codex-question"
          role="group"
          aria-label={q.header}
        >
          <strong>{q.question}</strong>
          {q.options?.map((opt) => (
            <Button
              key={opt.label}
              variant="plain"
              aria-pressed={answers[q.id] === opt.label}
              disabled={busy}
              onClick={() => setAnswers({ ...answers, [q.id]: opt.label })}
            >
              <b>{opt.label}</b> {opt.description}
            </Button>
          ))}
          {(!q.options?.length || q.isOther) && (
            <Input
              aria-label={q.question}
              maxLength={16000}
              disabled={busy}
              value={answers[q.id] ?? ""}
              onChange={(e) =>
                setAnswers({ ...answers, [q.id]: e.target.value })
              }
            />
          )}
        </div>
      ))}
      {error && <div role="alert">{t("codexUi.failed")}</div>}
      <div className="row">
        <Button
          size="sm"
          disabled={busy || questions.some((q) => !answers[q.id]?.trim())}
          onClick={() => void submit()}
        >
          {t("codexUi.answer")}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onClick={() => void submit(true)}
        >
          {t("codexUi.skip")}
        </Button>
      </div>
    </div>
  );
}
