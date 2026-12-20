import { useEffect, type MutableRefObject } from "react";
import type { ComposeDraftState } from "../types/settings";

const DRAFT_EVICTED_EVENT = "omnimail:draft-evicted";

function toCleanDraftId(id: string): string {
  const trimmed = id.trim();
  return trimmed.startsWith("draftmsg-")
    ? trimmed.slice("draftmsg-".length)
    : trimmed;
}

export function notifyDraftMailIdsEvicted(mailIds: readonly string[]): void {
  if (typeof window === "undefined") return;
  const draftIds = mailIds
    .filter((id) => id.trim().startsWith("draftmsg-"))
    .map(toCleanDraftId)
    .filter(Boolean);
  if (draftIds.length === 0) return;
  window.dispatchEvent(
    new CustomEvent<string[]>(DRAFT_EVICTED_EVENT, { detail: draftIds }),
  );
}

export function useCloseEvictedDraft(
  draftRef: MutableRefObject<ComposeDraftState | null>,
  closeDraft: () => void,
): void {
  useEffect(() => {
    const onEvicted = (ev: Event) => {
      const cur = draftRef.current;
      const ids = (ev as CustomEvent<string[]>).detail;
      if (!cur || !Array.isArray(ids)) return;
      if (ids.includes(toCleanDraftId(cur.id))) {
        closeDraft();
      }
    };
    window.addEventListener(DRAFT_EVICTED_EVENT, onEvicted);
    return () => window.removeEventListener(DRAFT_EVICTED_EVENT, onEvicted);
  }, [closeDraft, draftRef]);
}
