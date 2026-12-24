import { useCallback, useLayoutEffect, useState } from "react";
import {
  translationAiReady,
  translationScope,
} from "../components/mail/translation/translationChannels";
import { getCurrentLanguage, t } from "../i18n";
import { parseBackendError } from "../services/backendClient";
import type { ChatBubble } from "../types/chat";
import type { AppSettings } from "../types/settings";
import {
  buildDemoTranslationMap,
  fetchDesktopBubbleTranslation,
  isForeignLanguageParagraphs,
} from "./chatTranslationHelpers";
import { isWailsDesktop } from "./storageHelpers";
import type { useToasts } from "./useToasts";

export interface BubbleTranslationState {
  phase: "pending" | "ready" | "failed";
  visible: boolean;
  segments: Record<string, string | undefined>;
}

export function useChatTranslations(
  profileId: string,
  settings: AppSettings,
  toastStore: ReturnType<typeof useToasts>,
) {
  const [bilingualMode, setBilingualMode] = useState(false);
  const [entries, setEntries] = useState<
    Record<string, BubbleTranslationState>
  >({});
  const scope = translationScope(profileId, settings);
  const [session, setSession] = useState(() => ({
    scope,
    pending: new Map<string, AbortController>(),
  }));
  if (session.scope !== scope) {
    setSession({ scope, pending: new Map() });
    setEntries({});
    setBilingualMode(false);
  }
  useLayoutEffect(
    () => () => {
      for (const request of session.pending.values()) request.abort();
    },
    [session],
  );
  const needsAi =
    settings.translationProvider === "ai" && !translationAiReady(settings);

  const runTranslateBubble = useCallback(
    async (bubble: ChatBubble, silent = false) => {
      const mailId = bubble.id;
      if (!mailId || session.pending.has(mailId)) return;
      const target = getCurrentLanguage().startsWith("en") ? "en" : "zh-CN";

      if (!isWailsDesktop()) {
        setEntries((prev) => ({
          ...prev,
          [mailId]: {
            phase: "ready",
            visible: true,
            segments: buildDemoTranslationMap(bubble.cleanParagraphs, target),
          },
        }));
        return;
      }

      if (!settings.translationEnabled || needsAi) {
        if (!silent) {
          toastStore.pushToast({
            tone: "warning",
            title: t(
              needsAi
                ? "translation.aiEngineNotReady"
                : "translation.disabledInSettings",
            ),
          });
        }
        return;
      }

      const request = new AbortController();
      session.pending.set(mailId, request);
      const pending = (delta: BubbleTranslationState["segments"] = {}) =>
        setEntries((prev) => ({
          ...prev,
          [mailId]: {
            phase: "pending",
            visible: true,
            segments: { ...prev[mailId]?.segments, ...delta },
          },
        }));
      pending();
      try {
        const result = await fetchDesktopBubbleTranslation({
          profileId,
          mailId,
          signal: request.signal,
          provider: settings.translationProvider,
          target,
          onBatch: pending,
        });
        if (request.signal.aborted) return;
        setEntries((prev) => ({
          ...prev,
          [mailId]: {
            phase:
              result.completedSegments === result.totalSegments
                ? "ready"
                : "failed",
            visible: true,
            segments: result.segments ?? {},
          },
        }));
      } catch (err) {
        if (request.signal.aborted) return;
        setEntries((prev) => ({
          ...prev,
          [mailId]: {
            phase: "failed",
            visible: false,
            segments: prev[mailId]?.segments ?? {},
          },
        }));
        if (!silent) {
          toastStore.pushToast({
            tone: "warning",
            title: parseBackendError(err).message,
          });
        }
      } finally {
        session.pending.delete(mailId);
      }
    },
    [
      profileId,
      session,
      needsAi,
      settings.translationEnabled,
      settings.translationProvider,
      toastStore,
    ],
  );

  const toggleBubbleTranslation = useCallback(
    (bubble: ChatBubble) => {
      const existing = entries[bubble.id];
      if (existing?.phase === "ready") {
        setEntries((prev) => ({
          ...prev,
          [bubble.id]: { ...existing, visible: !existing.visible },
        }));
        return;
      }
      void runTranslateBubble(bubble, false);
    },
    [entries, runTranslateBubble],
  );

  const toggleBilingualStream = useCallback(
    (messages: ChatBubble[]) => {
      setBilingualMode(!bilingualMode);
      if (bilingualMode) return;
      const uiLang = getCurrentLanguage();
      const incoming = messages.filter(
        (m) =>
          m.direction === "in" &&
          isForeignLanguageParagraphs(m.cleanParagraphs, uiLang),
      );
      for (const bubble of incoming.slice(-6)) {
        const existing = entries[bubble.id];
        if (!existing || existing.phase === "failed") {
          void runTranslateBubble(bubble, true);
        } else if (!existing.visible) {
          toggleBubbleTranslation(bubble);
        }
      }
    },
    [bilingualMode, entries, runTranslateBubble, toggleBubbleTranslation],
  );

  return {
    bilingualMode,
    bubbleTranslations: entries,
    toggleBubbleTranslation,
    toggleBilingualStream,
  };
}
