import { useCallback, useRef, useState } from "react";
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
  const inflightRef = useRef<Set<string>>(new Set());

  const runTranslateBubble = useCallback(
    async (bubble: ChatBubble, silent = false) => {
      const mailId = bubble.id;
      if (!mailId || inflightRef.current.has(mailId)) return;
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

      if (!settings.translationEnabled) {
        if (!silent) {
          toastStore.pushToast({
            tone: "warning",
            title: t("translation.disabledInSettings"),
          });
        }
        return;
      }

      inflightRef.current.add(mailId);
      setEntries((prev) => ({
        ...prev,
        [mailId]: {
          phase: "pending",
          visible: true,
          segments: prev[mailId]?.segments ?? {},
        },
      }));

      try {
        const segments = await fetchDesktopBubbleTranslation({
          profileId,
          mailId,
          provider: settings.translationProvider,
          target,
          onBatch: (batchSegs) =>
            setEntries((prev) => ({
              ...prev,
              [mailId]: {
                phase: "pending",
                visible: true,
                segments: { ...(prev[mailId]?.segments ?? {}), ...batchSegs },
              },
            })),
        });
        setEntries((prev) => ({
          ...prev,
          [mailId]: {
            phase: "ready",
            visible: true,
            segments: Object.keys(segments).length
              ? segments
              : (prev[mailId]?.segments ?? {}),
          },
        }));
      } catch (err) {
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
        inflightRef.current.delete(mailId);
      }
    },
    [
      profileId,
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
      setBilingualMode((prev) => {
        const next = !prev;
        if (next) {
          const uiLang = getCurrentLanguage();
          for (const b of messages
            .filter(
              (m) =>
                m.direction === "in" &&
                isForeignLanguageParagraphs(m.cleanParagraphs, uiLang),
            )
            .slice(-6)) {
            if (!entries[b.id] || entries[b.id].phase === "failed") {
              void runTranslateBubble(b, true);
            } else if (!entries[b.id].visible) {
              setEntries((cur) => ({
                ...cur,
                [b.id]: { ...cur[b.id], visible: true },
              }));
            }
          }
        }
        return next;
      });
    },
    [entries, runTranslateBubble],
  );

  return {
    bilingualMode,
    bubbleTranslations: entries,
    toggleBubbleTranslation,
    toggleBilingualStream,
  };
}
