import { useCallback, useState } from "react";
import { summaryAction } from "../components/ai/aiAnalysisPrompt";
import { hasUsableSummary } from "../components/ai/autoMailSummary";
import type { SourceLanguage } from "../components/mail/translation/translationLanguages";
import { AI_INSIGHTS_BY_MAIL } from "../data/mails";
import { parseBackendError } from "../services/backendClient";
import type { MailItem } from "../types/mail";
import type { MailAiAction } from "../types/mailAi";
import type { AiMailInsight } from "../types/workspace";
import { mapErrorToAiStatus, runMailAiTransport } from "./aiActionRunner";
import { chatTurnPair } from "./aiChatTurns";
import { isWailsDesktop } from "./storageHelpers";
import { useAiMailCache } from "./useAiMailCache";
import { useAiMailRequest, type AiMailRun } from "./useAiMailRequest";
import { useSensitiveGuard } from "./useSensitiveGuard";

export function useAiStore() {
  const [aiOpen, setAiOpen] = useState(false);
  const guard = useSensitiveGuard();
  const cache = useAiMailCache(guard.isSensitiveOverridden);
  const { insights, chats, loadCachedForMail, saveInsight, addTurns, clear } =
    cache;
  const {
    recordSensitiveBlock,
    allowSensitiveOnce: allowGuardOnce,
    revokeSensitiveOverride: revokeGuardOverride,
    resetSensitiveGuard,
    isSensitiveOverridden,
  } = guard;

  const saveTurnPair = useCallback(
    (run: AiMailRun, answer: string) => {
      addTurns(run.mailId, chatTurnPair(run, answer));
    },
    [addTurns],
  );
  const {
    result,
    dismissStatus,
    markFailure,
    clearMailFailure,
    pending,
    analysis,
    saveResponse,
    getActive,
    begin,
    settle,
    stopGeneration,
    resetRequest,
  } = useAiMailRequest(saveTurnPair);

  const captureSensitiveCode = useCallback(
    (mailId: string, code: string, message: string) => {
      if (code === "ERR_AI_SENSITIVE_SOFT_BLOCKED") {
        recordSensitiveBlock(mailId, "soft", message);
      } else if (code === "ERR_AI_SENSITIVE_BLOCKED") {
        recordSensitiveBlock(mailId, "hard", message);
      }
    },
    [recordSensitiveBlock],
  );
  const dispatch = useCallback(
    (
      mailId: string,
      action: MailAiAction,
      confirmed: boolean,
      auto = false,
      allowSensitiveOverride?: boolean,
    ) => {
      const run = begin(mailId, action, auto);
      if (!run) return;
      const override =
        !auto &&
        Boolean(allowSensitiveOverride ?? isSensitiveOverridden(mailId));
      runMailAiTransport({
        run,
        mailId,
        action,
        confirmed,
        auto,
        allowSensitiveOverride: override,
        getActive,
        settle,
        saveInsight,
        saveResponse,
        onFail: (err) => {
          const parsed = parseBackendError(err);
          if (
            settle(
              run,
              mapErrorToAiStatus(parsed.code, parsed.message),
              parsed.message,
            )
          )
            captureSensitiveCode(mailId, parsed.code, parsed.message);
        },
      });
    },
    [
      begin,
      captureSensitiveCode,
      getActive,
      isSensitiveOverridden,
      saveInsight,
      saveResponse,
      settle,
    ],
  );
  const runAction = useCallback(
    (
      mailId: string,
      action: MailAiAction,
      confirmed: boolean,
      allowSensitiveOverride?: boolean,
    ) => dispatch(mailId, action, confirmed, false, allowSensitiveOverride),
    [dispatch],
  );
  const autoSummarize = useCallback(
    (mailId: string, source: SourceLanguage) =>
      dispatch(mailId, summaryAction(source), false, true),
    [dispatch],
  );
  const onCacheReadFailure = useCallback(
    (mailId: string, err: unknown) => {
      const { code, message } = parseBackendError(err);
      captureSensitiveCode(mailId, code, message);
      if (
        code === "ERR_AI_SENSITIVE_SOFT_BLOCKED" &&
        isSensitiveOverridden(mailId)
      ) {
        return;
      }
      markFailure(mailId);
    },
    [captureSensitiveCode, isSensitiveOverridden, markFailure],
  );
  const allowSensitiveOnce = useCallback(
    (mailId: string) => {
      allowGuardOnce(mailId);
      clearMailFailure(mailId);
    },
    [allowGuardOnce, clearMailFailure],
  );
  const revokeSensitiveOverride = useCallback(
    (mailId: string) => {
      revokeGuardOverride(mailId);
      stopGeneration(mailId);
    },
    [revokeGuardOverride, stopGeneration],
  );
  const reset = useCallback(() => {
    resetRequest();
    resetSensitiveGuard();
    clear();
    setAiOpen(false);
  }, [clear, resetRequest, resetSensitiveGuard]);

  function getInsight(mail: MailItem | null): AiMailInsight | null {
    if (!mail) return null;
    if (!isWailsDesktop()) return AI_INSIGHTS_BY_MAIL[mail.id] ?? null;
    return insights[mail.id] ?? null;
  }

  function getChats(mailId?: string) {
    if (!mailId) return [];
    const saved = chats[mailId] ?? [];
    return pending?.mailId === mailId
      ? [...saved, ...chatTurnPair(pending, pending.answer)]
      : saved;
  }

  return {
    analysis,
    aiOpen,
    setAiOpen,
    result,
    dismissStatus,
    sensitive: guard.sensitive,
    sensitiveBlocks: guard.sensitiveBlocks,
    overriddenSensitiveIds: guard.overriddenSensitiveIds,
    recordSensitiveBlock,
    allowSensitiveOnce,
    revokeSensitiveOverride,
    isSensitiveOverridden,
    isSensitiveBlocked: guard.isSensitiveBlocked,
    pendingMailId: pending?.mailId,
    pendingRequestId: pending?.requestId,
    loadCachedForMail,
    onCacheReadFailure,
    getInsight,
    hasMailSummary: (mail: Pick<MailItem, "id" | "aiSummarized">) =>
      Boolean(mail.aiSummarized || hasUsableSummary(insights[mail.id])),
    getChats,
    history: cache.history,
    runAction,
    autoSummarize,
    stopGeneration,
    reset,
  };
}
