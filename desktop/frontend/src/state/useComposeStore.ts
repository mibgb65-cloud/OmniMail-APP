import { useCallback, useLayoutEffect, useRef, useState } from "react";
import { composeApi, parseBackendError } from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type { MailItem } from "../types/mail";
import type { ComposeDraftState } from "../types/settings";
import {
  appendAttachmentsToDraftRef,
  buildBrowserNewDraft,
  buildBrowserReplyDraft,
  classifyCreateDraftFailure,
  flushDraftSnapshotBeforeReplace,
  useComposeAutoSave,
  type ComposePrefillInput,
  type OpenPrefilledResult,
  type ReplyComposeOptions,
} from "./composeDraftHelpers";
import { draftContentFingerprint } from "./draftContentFingerprint";
import { useCloseEvictedDraft } from "./draftEviction";
import { isWailsDesktop } from "./storageHelpers";

export type { ComposePrefillInput, OpenPrefilledResult };

export function useComposeStore(
  accounts: EmailAccount[],
  defaultAccountId: string,
  quickReplyScope: string,
) {
  const [draft, setDraft] = useState<ComposeDraftState | null>(null);
  const [quickReply, setQuickReply] = useState({ scope: "", text: "" });
  const quickReplyText =
    quickReply.scope === quickReplyScope ? quickReply.text : "";
  const setQuickReplyText = (text: string) =>
    setQuickReply({ scope: quickReplyScope, text });
  const lastSavedFpRef = useRef("");
  const draftRef = useRef<ComposeDraftState | null>(null);
  const accountsRef = useRef(accounts);
  useLayoutEffect(() => {
    draftRef.current = draft;
    accountsRef.current = accounts;
  }, [draft, accounts]);

  const applyActiveDraft = useCallback((next: ComposeDraftState | null) => {
    draftRef.current = next;
    setDraft(next);
  }, []);

  useComposeAutoSave(draft, lastSavedFpRef, setDraft);

  const flushPreviousDraft = useCallback(
    () =>
      flushDraftSnapshotBeforeReplace(draftRef.current, lastSavedFpRef.current),
    [],
  );

  const openPrefilledCompose = useCallback(
    async (input?: ComposePrefillInput): Promise<OpenPrefilledResult> => {
      const replacedExisting = await flushPreviousDraft();
      if (isWailsDesktop()) {
        try {
          const created = await composeApi.createDraft({
            mode: input?.copyDraftMailId ? "draft-copy" : "new",
            replyToMailId: input?.copyDraftMailId,
            accountId: input?.accountId,
            prefillTo: input?.to,
            prefillCc: input?.cc,
            prefillBcc: input?.bcc,
            subject: input?.subject ?? "",
            body: input?.body ?? "",
          });
          if (!created) return { status: "error", message: "" };
          lastSavedFpRef.current = draftContentFingerprint(created);
          applyActiveDraft({
            ...created,
            minimized: false,
            ...(input?.calendarInvite
              ? { calendarInvite: input.calendarInvite }
              : {}),
          });
          return { status: "opened", replacedExisting };
        } catch (err) {
          return classifyCreateDraftFailure(
            parseBackendError(err),
            accountsRef.current.length,
          );
        }
      }
      applyActiveDraft(buildBrowserNewDraft(accounts, defaultAccountId, input));
      return { status: "opened", replacedExisting };
    },
    [accounts, applyActiveDraft, defaultAccountId, flushPreviousDraft],
  );

  const openNewCompose = useCallback(
    (
      prefillTo?: string[],
      prefillSubject?: string,
      calendarInvite?: ComposeDraftState["calendarInvite"],
    ) => {
      void openPrefilledCompose({
        to: prefillTo,
        subject: prefillSubject,
        calendarInvite,
      });
    },
    [openPrefilledCompose],
  );

  const openReplyCompose = useCallback(
    (
      mail: MailItem,
      mode: "reply" | "reply-all" | "forward",
      lockOriginal: boolean,
      options?: ReplyComposeOptions,
    ) => {
      if (isWailsDesktop()) {
        void flushPreviousDraft().then(() =>
          composeApi
            .createDraft({
              mode,
              replyToMailId: mail.id,
              prefillTo: options?.prefillTo,
              body: options?.body,
            })
            .then((created) => {
              if (created) {
                lastSavedFpRef.current = draftContentFingerprint(created);
                applyActiveDraft(created);
              }
            })
            .catch(() => undefined),
        );
        return;
      }
      const self = accountsRef.current.find((a) => a.id === mail.accountId);
      applyActiveDraft(
        buildBrowserReplyDraft(mail, mode, lockOriginal, options, self?.email),
      );
    },
    [applyActiveDraft, flushPreviousDraft],
  );

  const openSavedDraft = useCallback(
    (draftOrMailId: string) => {
      if (!isWailsDesktop()) return;
      void composeApi
        .getDraft(draftOrMailId)
        .then((loaded) => {
          if (loaded) {
            lastSavedFpRef.current = draftContentFingerprint(loaded);
            applyActiveDraft({ ...loaded, minimized: false });
          }
        })
        .catch(() => undefined);
    },
    [applyActiveDraft],
  );

  const updateDraft = useCallback((patch: Partial<ComposeDraftState>) => {
    setDraft((prev) => {
      const next = prev ? { ...prev, ...patch } : prev;
      draftRef.current = next;
      return next;
    });
  }, []);

  const appendDraftAttachments = useCallback(
    (incoming: ComposeDraftState["attachments"], targetDraftId?: string) =>
      appendAttachmentsToDraftRef(draftRef, setDraft, incoming, targetDraftId),
    [],
  );

  const closeDraft = useCallback(
    () => applyActiveDraft(null),
    [applyActiveDraft],
  );
  useCloseEvictedDraft(draftRef, closeDraft);

  const discardDraft = useCallback(async () => {
    const prev = draftRef.current;
    applyActiveDraft(null);
    if (prev && isWailsDesktop()) {
      await composeApi.deleteDraft(prev.id).catch(() => undefined);
    }
  }, [applyActiveDraft]);

  return {
    draft,
    setDraft,
    openPrefilledCompose,
    openNewCompose,
    openReplyCompose,
    openSavedDraft,
    updateDraft,
    appendDraftAttachments,
    closeDraft,
    discardDraft,
    quickReplyText,
    setQuickReplyText,
  };
}
