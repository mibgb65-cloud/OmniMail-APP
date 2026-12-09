import { Events } from "@wailsio/runtime";
import { useEffect, useRef } from "react";
import {
  CancelAiRequest,
  TranslateMail,
} from "../../../../bindings/omnimail/services/aiservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import type { SensitiveBlockTier } from "../../../state/sensitiveGuardState";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { TranslationProvider } from "../../../types/settings";
import { readBatch } from "./translationProgress";
import { runTranslationRequest } from "./translationRequest";
import {
  applyTranslationBatch,
  canReuseTranslation,
  changeTranslationMode,
  failTranslation,
  finishTranslation,
  matchesTranslationRequest,
  startTranslation,
  type TranslationEntry,
} from "./translationStreamState";
import type { TranslationOptions } from "./translationTypes";

export type UpdateTranslationEntry = (
  update: (entry?: TranslationEntry) => TranslationEntry | undefined,
) => void;

export function useTranslationRequests({
  profileId,
  provider,
  mailId,
  token,
  disabled,
  entry,
  isSensitiveOverridden,
  onSensitiveBlock,
  updateFor,
}: {
  profileId: string;
  provider: TranslationProvider;
  mailId: string;
  token: object;
  disabled: boolean;
  entry?: TranslationEntry;
  isSensitiveOverridden: boolean;
  onSensitiveBlock: (
    mailId: string,
    tier: SensitiveBlockTier,
    reason: string,
  ) => void;
  updateFor: (options: TranslationOptions) => UpdateTranslationEntry;
}) {
  const { t } = useI18n();
  const running = useRef(new Map<object, Map<string, () => void>>());
  useEffect(() => {
    const requests = running.current;
    return () => {
      for (const cancel of requests.get(token)?.values() ?? []) cancel();
      requests.delete(token);
    };
  }, [token]);

  const translate = async (
    options: TranslationOptions,
    preserveMode = false,
    allowSensitiveOverride?: boolean,
    forceRefresh = false,
  ) => {
    if (!mailId || disabled || entry?.phase === "pending") return;
    const update = updateFor(options);
    if (!forceRefresh && canReuseTranslation(entry, options, provider)) {
      update(
        (current) => current && changeTranslationMode(current, options.mode),
      );
      return;
    }
    const scope = running.current.get(token) ?? new Map<string, () => void>();
    if (scope.has(mailId)) return;
    running.current.set(token, scope);
    const key = { profileId, mailId, requestId: crypto.randomUUID() };
    let stopped = false;
    const cancel = () => {
      stopped = true;
      void CancelAiRequest(key.requestId).catch(() => undefined);
    };
    scope.set(mailId, cancel);
    const shouldOverride = Boolean(
      allowSensitiveOverride ?? isSensitiveOverridden,
    );
    update((previous) =>
      startTranslation(
        key,
        options,
        provider,
        previous,
        preserveMode,
        forceRefresh,
      ),
    );
    try {
      if (!isWailsDesktop()) throw new Error(t("translation.desktopOnlyError"));
      const snapshot = await runTranslationRequest(
        key,
        (listener) =>
          Events.On("omnimail:mail:translation-batch", (event) =>
            listener(event.data),
          ),
        () => {
          const request = TranslateMail({
            ...key,
            provider,
            source: options.source,
            target: options.target,
            includeSubject: options.includeSubject,
            consentConfirmed: true,
            resume: !forceRefresh && entry?.phase === "partial",
            forceRefresh,
            allowSensitiveOverride: shouldOverride || undefined,
          });
          return request;
        },
        (payload) => {
          const batch = readBatch(key, payload);
          if (batch?.initial && stopped) cancel();
          if (batch) update((current) => applyTranslationBatch(current, batch));
        },
        matchesTranslationRequest,
      );
      const result = readBatch(key, snapshot);
      if (!result) throw new Error(t("translation.invalidResultError"));
      update((current) => finishTranslation(current, result));
    } catch (err) {
      const { code, message } = parseBackendError(err);
      if (code === "ERR_AI_SENSITIVE_SOFT_BLOCKED") {
        onSensitiveBlock(mailId, "soft", message);
      } else if (code === "ERR_AI_SENSITIVE_BLOCKED") {
        onSensitiveBlock(mailId, "hard", message);
      }
      update((current) =>
        failTranslation(
          current,
          key,
          stopped ? "" : code ? message : t("translation.failedCheckSettings"),
          code || undefined,
          stopped && !code?.includes("SENSITIVE"),
        ),
      );
    } finally {
      scope.delete(mailId);
      if (!scope.size) running.current.delete(token);
    }
  };
  return {
    translate,
    cancel: () => running.current.get(token)?.get(mailId)?.(),
  };
}
