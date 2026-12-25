import { t } from "../i18n";
import { aiApi } from "../services/backendClient";
import type { MailAiAction } from "../types/mailAi";
import type { AiMailInsight, AiRunStatus } from "../types/workspace";
import { isWailsDesktop } from "./storageHelpers";
import type { AiMailRun } from "./useAiMailRequest";

export function mapErrorToAiStatus(code: string, message: string): AiRunStatus {
  const low = `${code} ${message}`.toLowerCase();
  if (
    code === "ERR_AI_SENSITIVE_BLOCKED" ||
    code === "ERR_AI_SENSITIVE_SOFT_BLOCKED" ||
    low.includes("sensitive")
  )
    return "disabled-sensitive";
  if (/invalid-key|401|403|api key/.test(low)) return "invalid-key";
  if (/quota|429/.test(low)) return "quota-exceeded";
  if (/unavailable|无法连接/.test(low)) return "unavailable";
  return "error";
}

export function runMailAiTransport({
  run,
  mailId,
  action,
  confirmed,
  auto,
  allowSensitiveOverride,
  getActive,
  settle,
  saveInsight,
  saveResponse,
  onFail,
}: {
  run: AiMailRun;
  mailId: string;
  action: MailAiAction;
  confirmed: boolean;
  auto: boolean;
  allowSensitiveOverride: boolean;
  getActive: (requestId: string, mailId: string) => AiMailRun | null;
  settle: (run: AiMailRun, status: AiRunStatus, detail?: string) => boolean;
  saveInsight: (mailId: string, insight: AiMailInsight) => void;
  saveResponse: (run: AiMailRun, answer: string) => void;
  onFail: (err: unknown) => void;
}) {
  if (!isWailsDesktop()) {
    const timer = window.setTimeout(() => {
      if (settle(run, "idle")) saveResponse(run, t("ai.previewAnalyzedReply"));
    }, 450);
    run.cancel = () => window.clearTimeout(timer);
    return;
  }
  const overrideField = allowSensitiveOverride
    ? { allowSensitiveOverride: true }
    : {};
  if (action.kind === "summary" || action.kind === "draft") {
    const base = {
      requestId: run.requestId,
      sourceLanguage: action.sourceLanguage,
      ...overrideField,
    };
    const request =
      action.kind === "summary"
        ? aiApi.summarizeMail(mailId, confirmed, Boolean(action.forceRefresh), {
            ...base,
            autoTriggered: auto,
          })
        : aiApi.generateReplyDraft(mailId, confirmed, {
            ...base,
            targetLanguage: action.targetLanguage,
            tone: action.tone,
            direction: action.direction,
          });
    run.cancel = () => void request.cancel().catch(() => undefined);
    void request
      .then((insight) => {
        if (settle(run, "idle")) saveInsight(mailId, insight);
      })
      .catch(onFail);
    return;
  }
  run.cancel = () =>
    void aiApi.cancelRequest(run.requestId).catch(() => undefined);
  void aiApi
    .askMailStream({
      requestId: run.requestId,
      mailId,
      question: action.question,
      analysisOnly: action.kind === "analysis",
      consentConfirmed: confirmed,
      ...overrideField,
    })
    .then(() => {
      if (!getActive(run.requestId, mailId)) run.cancel?.();
    })
    .catch(onFail);
}
