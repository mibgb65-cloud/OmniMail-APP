import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { resolveMailSensitiveBlock } from "../../../state/sensitiveGuardState";
import type { MailItem } from "../../../types/mail";
import type { AiMailInsight } from "../../../types/workspace";
import { Icon } from "../../common/Icon";
import type { SourceLanguage } from "../../mail/translation/translationLanguages";
import { Button } from "../../ui/button";
import { AiMarkdown } from "../AiMarkdown";
import { AiPrivacyBadge } from "../AiPrivacyBadge";
import { AiReplyDraftCard } from "../AiReplyDraftCard";
import { AiSensitiveGuardCard } from "../AiSensitiveGuardCard";
import { AiStatusPanel } from "../AiStatusPanel";
import { AiSummaryCard } from "../AiSummaryCard";
import { summaryAction } from "../aiAnalysisPrompt";
import { hasUsableSummary } from "../autoMailSummary";
import type { ReaderAction } from "./ReaderAiBar";

export type MailBlock = ReturnType<typeof resolveMailSensitiveBlock>;

export function ReaderAiResult({
  mail,
  selection,
  selected,
  insight,
  source,
  foreignLanguage,
  onClose,
  block,
}: {
  mail: MailItem;
  selection?: ReaderAction;
  selected: ReaderAction["kind"];
  insight: AiMailInsight | null;
  source: SourceLanguage;
  foreignLanguage?: SourceLanguage;
  onClose: () => void;
  block: MailBlock;
}) {
  const { t, isEn } = useI18n();
  const { aiStore, requestAiAction } = useApp();
  const [direction, setDirection] = useState("");
  const { result, analysis } = aiStore;
  const run =
    result.run?.mailId === mail.id &&
    result.run.action.kind === selected &&
    (result.run.action.kind !== "analysis" ||
      (selection?.kind === "analysis" &&
        result.run.action.question === selection.question))
      ? result.run
      : undefined;
  const busy = result.status === "processing";
  const uiLanguage = isEn ? "en" : "zh-CN";
  const ready = selected === "summary" && hasUsableSummary(insight, uiLanguage);
  const props = { insight, busy, source, foreignLanguage };
  const title =
    selected === "summary"
      ? (!block && ready && insight?.summaryTitle) || t("ai.emailSummary")
      : selection?.kind === "analysis"
        ? selection.label
        : t("ai.smartReplyDraft");
  const allow = () => {
    if (!selection || block?.tier !== "soft") return;
    aiStore.allowSensitiveOnce(mail.id);
    if (selection.kind !== "draft")
      aiStore.runAction(mail.id, selection, true, true);
  };
  return (
    <div className="reader-ai-result">
      <div className="reader-ai-result-top">
        <strong className="reader-result-title">{title}</strong>
        {!block && <AiPrivacyBadge action={selected} direction={direction} />}
        {selected === "summary" && ready && !block && (
          <Button
            variant="iconCompact"
            disabled={busy}
            aria-label={t("ai.resummarizeTip")}
            title={t("ai.resummarizeTip")}
            onClick={() =>
              requestAiAction(
                t("ai.resummarizeTip"),
                summaryAction(source, true),
              )
            }
          >
            <Icon name="refresh" size={14} />
          </Button>
        )}
        <Button
          variant="iconCompact"
          aria-label={t("ai.collapseResult")}
          title={t("ai.collapseResult")}
          onClick={onClose}
        >
          <Icon name="chevronUp" size={15} />
        </Button>
      </div>
      {block ? (
        <AiSensitiveGuardCard
          tier={block.tier}
          reason={block.reason}
          busy={busy}
          onAllowOnce={allow}
        />
      ) : (
        <>
          {run && (
            <AiStatusPanel
              status={result.status}
              detail={result.detail}
              onRetry={() =>
                requestAiAction(t("ai.retryCurrentAction"), run.action)
              }
            />
          )}
          {(!run || ready) && selected === "summary" && (
            <AiSummaryCard {...props} uiLanguage={uiLanguage} />
          )}
          {selected === "draft" && (
            <AiReplyDraftCard
              {...props}
              direction={direction}
              onDirectionChange={(text) => {
                if (run && !busy) aiStore.dismissStatus();
                setDirection(text);
              }}
            />
          )}
          {selection?.kind === "analysis" && (
            <div className="ai-card">
              {analysis?.mailId === mail.id &&
              analysis.label === selection.label &&
              analysis.answer ? (
                <AiMarkdown text={analysis.answer} />
              ) : (
                !run && (
                  <div>
                    <Button
                      variant="secondary"
                      size="sm"
                      onClick={() =>
                        requestAiAction(selection.label, selection)
                      }
                    >
                      {selection.label}
                    </Button>
                  </div>
                )
              )}
            </div>
          )}
        </>
      )}
    </div>
  );
}
