import {
  useEffect,
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
} from "react";
import { composeApi } from "../services/backendClient";
import type { ComposeDraftState } from "../types/settings";
import { draftContentFingerprint } from "./draftContentFingerprint";
import { isWailsDesktop } from "./storageHelpers";

export {
  buildBrowserNewDraft,
  buildBrowserReplyDraft,
  type ComposePrefillInput,
  type ReplyComposeOptions,
} from "./browserDraftBuilders";

export type OpenPrefilledResult =
  | { status: "opened"; replacedExisting: boolean }
  | { status: "pin-locked" }
  | { status: "no-account" }
  | { status: "error"; message: string };

export function hasMeaningfulDraftContent(
  d: ComposeDraftState | null | undefined,
): boolean {
  if (!d) return false;
  if (
    d.to.length ||
    d.cc.length ||
    d.bcc.length ||
    d.subject.trim() ||
    d.attachments.length ||
    d.calendarInvite?.enabled
  ) {
    return true;
  }
  return (d.body.split(/(?:^|\n)--\s*\n/)[0] ?? "").trim().length > 0;
}

export async function flushDraftSnapshotBeforeReplace(
  prev: ComposeDraftState | null,
  lastSavedFp: string,
): Promise<boolean> {
  if (!prev) return false;
  const meaningful = hasMeaningfulDraftContent(prev);
  if (!isWailsDesktop()) return meaningful;
  if (meaningful) {
    if (draftContentFingerprint(prev) !== lastSavedFp) {
      await composeApi.saveDraft(prev).catch(() => undefined);
    }
    return true;
  }
  void composeApi.deleteDraft(prev.id).catch(() => undefined);
  return false;
}

export function appendAttachmentsToDraftRef(
  draftRef: MutableRefObject<ComposeDraftState | null>,
  setDraft: Dispatch<SetStateAction<ComposeDraftState | null>>,
  incoming: ComposeDraftState["attachments"],
  targetDraftId?: string,
): number {
  const base = draftRef.current;
  if (!incoming.length || !base || (targetDraftId && base.id !== targetDraftId))
    return 0;
  const optimistic = [...base.attachments, ...incoming];
  draftRef.current = { ...base, attachments: optimistic };
  setDraft((cur) => {
    if (!cur || (targetDraftId && cur.id !== targetDraftId)) return cur;
    const next = { ...cur, attachments: [...cur.attachments, ...incoming] };
    draftRef.current = next;
    return next;
  });
  return optimistic.reduce((sum, a) => sum + (a.sizeBytes ?? 0), 0);
}

export function useComposeAutoSave(
  draft: ComposeDraftState | null,
  lastSavedFpRef: MutableRefObject<string>,
  setDraft: Dispatch<SetStateAction<ComposeDraftState | null>>,
) {
  useEffect(() => {
    if (!draft || !isWailsDesktop()) return;
    const fp = draftContentFingerprint(draft);
    if (fp === lastSavedFpRef.current) return;
    const timer = window.setTimeout(() => {
      void composeApi
        .saveDraft(draft)
        .then((saved) => {
          lastSavedFpRef.current = draftContentFingerprint(saved);
          setDraft((prev) =>
            prev && prev.id === saved.id
              ? {
                  ...prev,
                  savedAt: saved.savedAt,
                  lockedAccount: saved.lockedAccount,
                }
              : prev,
          );
        })
        .catch(() => undefined);
    }, 2000);
    return () => window.clearTimeout(timer);
  }, [draft, lastSavedFpRef, setDraft]);
}

export function classifyCreateDraftFailure(
  parsed: { code: string; message: string },
  accountCount: number,
): OpenPrefilledResult {
  if (parsed.code === "ERR_PIN_REQUIRED") return { status: "pin-locked" };
  if (
    parsed.code === "ERR_INVALID_INPUT" &&
    (accountCount === 0 || /尚未添加任何邮箱|no.*account/i.test(parsed.message))
  ) {
    return { status: "no-account" };
  }
  return { status: "error", message: parsed.message };
}
