import { useCallback, useMemo, useState } from "react";
import type { ThreadMessage } from "../../../types/mail";
import {
  readTranslationPreferences,
  type TranslationPreferences,
} from "./translationPreferences";
import {
  translationContentVersion,
  updateScopedTranslation,
} from "./translationSessionCache";
import type { TranslationEntry } from "./translationStreamState";
import type { UpdateTranslationEntry } from "./useTranslationRequests";

export function useTranslationSession(
  scope: string,
  key: string,
  isEn: boolean,
  id: string,
  subject: string,
  message?: ThreadMessage,
) {
  const initialState = () => ({
    scope,
    token: {},
    entries: {} as Record<string, TranslationEntry>,
    preferences: readTranslationPreferences(key, isEn),
  });
  const [saved, setSaved] = useState(initialState);
  const state = saved.scope === scope ? saved : initialState();
  if (saved !== state) setSaved(state);
  const { entries, preferences, token } = state;
  const version = useMemo(
    () =>
      translationContentVersion([
        subject,
        message?.bodyHtml ?? "",
        ...(message?.bodyParagraphs ?? []),
      ]),
    [subject, message],
  );
  const entryKeyFor = useCallback(
    (opts: TranslationPreferences) =>
      JSON.stringify([id, version, opts.target, opts.includeSubject]),
    [id, version],
  );
  const entryKey = entryKeyFor(preferences);
  const updateFor = useCallback(
    (opts: TranslationPreferences): UpdateTranslationEntry => {
      const entryKey = entryKeyFor(opts);
      return (change) =>
        setSaved((p) => updateScopedTranslation(p, token, entryKey, change));
    },
    [entryKeyFor, token],
  );
  const update = useMemo(
    () => updateFor(preferences),
    [updateFor, preferences],
  );
  const savePreferences = (next: TranslationPreferences) => {
    setSaved((p) => (p.token === token ? { ...p, preferences: next } : p));
    try {
      localStorage.setItem(key, JSON.stringify(next));
    } catch {
      /* 本次进程仍可使用。 */
    }
  };
  return {
    rawEntry: entries[entryKey],
    preferences,
    token,
    update,
    updateFor,
    savePreferences,
  };
}
