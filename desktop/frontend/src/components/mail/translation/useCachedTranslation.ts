import { useEffect } from "react";
import { GetCachedMailTranslation } from "../../../../bindings/omnimail/services/aiservice";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { TranslationProvider } from "../../../types/settings";
import type { TranslationPreferences } from "./translationPreferences";
import { readBatch } from "./translationProgress";
import { finishTranslation, startTranslation } from "./translationStreamState";
import type { UpdateTranslationEntry } from "./useTranslationRequests";

export function useCachedTranslation(
  profileId: string,
  mailId: string,
  provider: TranslationProvider,
  preferences: TranslationPreferences,
  skip: boolean,
  update: UpdateTranslationEntry,
) {
  useEffect(() => {
    if (skip || !mailId || !isWailsDesktop()) return;
    let active = true;
    const options = { source: "auto" as const, ...preferences };
    const request = GetCachedMailTranslation({
      profileId,
      mailId,
      provider,
      target: options.target,
      includeSubject: options.includeSubject,
    });
    void request
      .then((saved) => {
        if (
          !active ||
          !saved.found ||
          saved.mailId !== mailId ||
          saved.profileId !== profileId ||
          saved.target !== options.target
        )
          return;
        const key = { profileId, mailId, requestId: saved.requestId };
        const batch = readBatch(key, saved);
        if (batch)
          update(
            (current) =>
              current ??
              finishTranslation(
                startTranslation(key, options, provider),
                batch,
              ),
          );
      })
      .catch(() => {
        /* 未命中或受守卫保护时不提示、不发起翻译。 */
      });
    return () => {
      active = false;
      void request.cancel().catch(() => undefined);
    };
  }, [profileId, mailId, provider, preferences, skip, update]);
}
