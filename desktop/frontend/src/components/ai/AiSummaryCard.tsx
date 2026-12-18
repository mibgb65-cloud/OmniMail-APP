import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { AiMailInsight } from "../../types/workspace";
import {
  languageCode,
  type SourceLanguage,
} from "../mail/translation/translationLanguages";
import { summaryAction } from "./aiAnalysisPrompt";
import { hasUsableSummary, normalizeSummaryDeadlines } from "./autoMailSummary";

export function AiSummaryCard({
  insight,
  busy,
  source,
  foreignLanguage,
  uiLanguage,
}: {
  insight: AiMailInsight | null;
  busy: boolean;
  source: SourceLanguage;
  foreignLanguage?: SourceLanguage;
  uiLanguage: "en" | "zh-CN";
}) {
  const { t } = useI18n();
  const { requestAiAction } = useApp();
  const ready = hasUsableSummary(insight, uiLanguage);
  const deadlines = ready ? normalizeSummaryDeadlines(insight.deadlines) : [];
  const summarizeLabel = t("ai.summarizeEmail");

  return (
    <section className="ai-card" aria-label={t("ai.emailSummary")}>
      {ready ? (
        <>
          <div className="reader-summary-copy">
            {foreignLanguage && (
              <Badge variant="ai">
                {languageCode(foreignLanguage)} → {languageCode(uiLanguage)}
              </Badge>
            )}
            <p className="ai-card-text">{insight.summary}</p>
          </div>
          {deadlines.length > 0 && (
            <div
              className="reader-deadlines"
              role="list"
              aria-label={t("ai.keyDatesAndTasks")}
            >
              {deadlines.map((item, index) => (
                <div
                  key={index}
                  role="listitem"
                  className="ai-deadline-row ai-summary-deadline"
                >
                  {item.label && (
                    <span className="ai-deadline-label">{item.label}</span>
                  )}
                  {item.timeText && (
                    <strong
                      className="ai-deadline-time"
                      data-urgent={item.urgent ? "true" : undefined}
                    >
                      {item.timeText}
                    </strong>
                  )}
                </div>
              ))}
            </div>
          )}
        </>
      ) : (
        <>
          <p className="ai-card-text">{t("ai.summaryIntro")}</p>
          <Button
            style={{ alignSelf: "flex-start" }}
            size="sm"
            disabled={busy}
            onClick={() =>
              requestAiAction(summarizeLabel, summaryAction(source))
            }
          >
            {summarizeLabel}
          </Button>
        </>
      )}
    </section>
  );
}
