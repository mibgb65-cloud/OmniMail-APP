import { useI18n } from "../../../i18n";
import type { CodexProgress } from "../../../types/agent";
import { Icon } from "../../common/Icon";

export function TurnProgress({
  progress,
  running,
}: {
  progress: CodexProgress;
  running: boolean;
}) {
  const { t } = useI18n();
  const { plan, mcpStatus } = progress;
  return (
    <>
      {plan?.length ? (
        <div className="codex-plan">
          <strong>
            {t("codexUi.plan")} ·{" "}
            {plan.filter((x) => x.status === "completed").length}/{plan.length}
          </strong>
          {progress.explanation && <span>{progress.explanation}</span>}
          {plan.map((p, i) => (
            <div key={i} data-step={p.status}>
              <Icon
                name={
                  p.status === "completed"
                    ? "checkCircle"
                    : p.status === "inProgress"
                      ? "clock"
                      : "minus"
                }
                size={14}
              />
              <span>{p.step}</span>
            </div>
          ))}
        </div>
      ) : null}
      {running && (mcpStatus === "failed" || mcpStatus === "cancelled") && (
        <span className="codex-usage" role="status">
          MCP · {t("codexUi.offline")}
        </span>
      )}
    </>
  );
}

export function TurnUsage({ progress }: { progress: CodexProgress }) {
  const { t, lang } = useI18n();
  const { usage, window } = progress;
  if (!usage) return null;
  const fmt = (n: number) => new Intl.NumberFormat(lang).format(n || 0);
  const title = t("codexUi.usage", {
    input: fmt(usage.inputTokens),
    output: fmt(usage.outputTokens),
    cached: fmt(usage.cachedInputTokens),
    reasoning: fmt(usage.reasoningOutputTokens),
  });

  return (
    <div className="codex-usage">
      <span title={title} aria-label={title}>
        {fmt(usage.totalTokens)} tokens
        {window && window > 0
          ? " · " +
            t("codexUi.context") +
            " " +
            Math.round((usage.totalTokens * 100) / window) +
            "%"
          : ""}
      </span>
    </div>
  );
}
