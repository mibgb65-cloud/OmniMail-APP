import { createContext, useContext, useMemo, type ReactNode } from "react";
import { t as globalT, useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { localizeSensitiveReason } from "../../../state/sensitiveGuardState";
import { detectMailLanguage } from "./translationLanguages";
import { useTranslationSession } from "./useTranslationSession";
import {
  deriveEffectiveTranslationEntry,
  revokeSoftTranslationEntry,
} from "./translationSensitiveSync";
import { useCachedTranslation } from "./useCachedTranslation";
import { changeTranslationMode } from "./translationStreamState";
import type { TranslationMode } from "./translationTypes";
import { useTranslationRequests } from "./useTranslationRequests";

function useMailTranslations() {
  const { lang, isEn, t } = useI18n();
  const { workspace, mailStore, aiStore } = useApp();
  const mail = mailStore.selectedMail;
  const profileId = workspace.activeProfileId;
  const key = `omnimail.translation.${profileId}`;
  const { settings } = workspace;
  const usesAI = settings.translationProvider === "ai";
  const providerEnabled =
    settings.translationEnabled && (!usesAI || settings.aiEnabled);
  const scope = JSON.stringify([
    key,
    isEn,
    providerEnabled,
    settings.translationProvider,
    ...(usesAI
      ? [settings.aiProvider, settings.aiBaseUrl, settings.aiModel]
      : [settings.translationEndpoint, settings.translationTimeoutSec]),
  ]);
  const id = mail?.id ?? "";
  const selectedMessage = mail?.messages.find((m) => m.id === id);
  const { rawEntry, preferences, token, update, updateFor, savePreferences } =
    useTranslationSession(
      scope,
      key,
      isEn,
      id,
      mail?.subject ?? "",
      selectedMessage,
    );
  const recordedBlock = id ? aiStore.sensitiveBlocks[id] : undefined;
  const hardBlocked =
    mail?.folder === "spam" ||
    mail?.folder === "trash" ||
    mail?.securityWarning?.level === "danger" ||
    recordedBlock?.tier === "hard";
  const isSensitiveOverridden =
    !hardBlocked && Boolean(id) && aiStore.overriddenSensitiveIds.has(id);
  const softReason = recordedBlock
    ? localizeSensitiveReason(recordedBlock.reason, lang)
    : "";
  const entry = deriveEffectiveTranslationEntry(
    hardBlocked && rawEntry?.errorCode !== "ERR_AI_SENSITIVE_BLOCKED"
      ? undefined
      : rawEntry,
    recordedBlock,
    isSensitiveOverridden,
    softReason,
  );
  const result = entry?.result;
  const detectedLanguage = useMemo(
    () =>
      detectMailLanguage(
        selectedMessage?.bodyParagraphs.join(" ") ||
          mail?.snippet ||
          mail?.subject ||
          "",
      ),
    [selectedMessage, mail?.snippet, mail?.subject],
  );
  const language =
    result && result.content.source !== "auto"
      ? result.content.source
      : detectedLanguage;
  const disabledReason = !settings.translationEnabled
    ? t("translation.disabledInSettings")
    : hardBlocked
      ? t("translation.blockedByPrivacy")
      : !providerEnabled
        ? t("translation.aiEngineNotReady")
        : "";
  const disabled = !id || Boolean(disabledReason);

  useCachedTranslation(
    profileId,
    id,
    settings.translationProvider,
    preferences,
    disabled || !!rawEntry,
    update,
  );
  const setMode = (mode: TranslationMode) =>
    update((current) => current && changeTranslationMode(current, mode));
  const revokeSensitiveTranslation = () => {
    if (!id) return;
    aiStore.revokeSensitiveOverride(id);
    update((cur) => revokeSoftTranslationEntry(cur, softReason));
  };

  const { translate, cancel } = useTranslationRequests({
    profileId,
    provider: settings.translationProvider,
    mailId: id,
    token,
    disabled,
    entry,
    isSensitiveOverridden,
    onSensitiveBlock: aiStore.recordSensitiveBlock,
    updateFor,
  });
  return {
    mailId: id,
    result,
    language,
    confirmedSource: result?.content.source ?? "auto",
    disabled,
    disabledReason,
    engineLabel: t(
      usesAI ? "translation.aiModel" : "translation.builtInFreeEngine",
    ),
    preferences,
    savePreferences,
    translate,
    cancel,
    setMode,
    pending: entry?.phase === "pending",
    partial: entry?.phase === "partial",
    hasTranslation: Boolean(entry?.completedSegments),
    failed: entry?.phase === "failed" || entry?.phase === "partial",
    completedSegments: entry?.completedSegments ?? 0,
    totalSegments: entry?.totalSegments ?? 0,
    failedSegments: entry?.failedSegments ?? 0,
    cached: !!entry?.cached,
    animateNew: !!entry?.animateNew,
    error: entry?.error,
    errorCode: entry?.errorCode,
    isSensitiveOverridden,
    revokeSensitiveTranslation,
    mode: entry?.mode ?? ("original" as TranslationMode),
    preferredMode: result?.options.mode ?? preferences.mode,
  };
}

const TranslationContext = createContext<ReturnType<
  typeof useMailTranslations
> | null>(null);

export function TranslationProvider({ children }: { children: ReactNode }) {
  const value = useMailTranslations();
  return (
    <TranslationContext.Provider value={value}>
      {children}
    </TranslationContext.Provider>
  );
}

export function useTranslation() {
  const value = useContext(TranslationContext);
  if (!value) throw new Error(globalT("translation.uninitializedError"));
  return value;
}
