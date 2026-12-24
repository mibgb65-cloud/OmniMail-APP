import { useProfileGuard } from "./useProfileGuard";
import { showSendWindow } from "./sendWindow";
import { useCallback } from "react";
import { t } from "../i18n";
import { composeApi, parseBackendError } from "../services/backendClient";
import type { useWorkspaceStore } from "./useWorkspaceStore";
import type { ComposeDraftState } from "../types/settings";
import { validateRecipientTokens } from "../utils/replyTarget";
import { createSentMailItem, type SendMailPayload } from "./mailFactory";
import { isWailsDesktop } from "./storageHelpers";
import type { useComposeStore } from "./useComposeStore";
import type { useMailStore } from "./useMailStore";
import type { useToasts } from "./useToasts";

export type FullSendPayload = SendMailPayload & {
  draft?: ComposeDraftState;
  replyToMailId?: string;
};

export function useSendMailAction(
  workspace: ReturnType<typeof useWorkspaceStore>,
  undoSendSeconds: number,
  mailStore: ReturnType<typeof useMailStore>,
  composeStore: ReturnType<typeof useComposeStore>,
  toastStore: ReturnType<typeof useToasts>,
) {
  const { accounts, activeProfileId, setOverlay } = workspace;
  const current = useProfileGuard(activeProfileId);
  return useCallback(
    (payload: FullSendPayload) => {
      const recipientsCheck = validateRecipientTokens([
        ...(payload.draft?.to ?? payload.to ?? []),
        ...(payload.draft?.cc ?? payload.cc ?? []),
        ...(payload.draft?.bcc ?? []),
      ]);
      if (recipientsCheck.valid.length === 0) {
        toastStore.pushToast({
          tone: "warning",
          title: t("compose.invalidRecipientAddress"),
        });
        return;
      }
      const account =
        accounts.find((a) => a.id === payload.accountId) ?? accounts[0];
      if (!isWailsDesktop()) {
        const created = createSentMailItem(account, payload);
        mailStore.addMail(created);
        toastStore.pushToast(
          {
            tone: "success",
            title: payload.scheduledAt
              ? t("toasts.queuedScheduledPreview", {
                  time: payload.scheduledAt,
                })
              : t("toasts.sendingViaPreview", {
                  account:
                    account?.shortTag ?? t("toasts.defaultMailboxFallback"),
                }),
            sendWindow: payload.scheduledAt
              ? undefined
              : {
                  jobId: created.id,
                  deadline: Date.now() + undoSendSeconds * 1000,
                  sendNow: () =>
                    mailStore.updateMail(created.id, {
                      statusBadge: undefined,
                    }),
                },
            detail: t("toasts.undoSecondsDetail", {
              seconds: undoSendSeconds,
            }),
            actionLabel: t("toasts.undoSendAction"),
            onAction: () => {
              mailStore.permanentDelete([created.id]);
              composeStore.openNewCompose(payload.to);
            },
          },
          undoSendSeconds * 1000,
        );
        return;
      }
      void (async () => {
        let targetDraft = payload.draft;
        const recover = (err: unknown) => {
          if (!current()) return;
          toastStore.pushToast({
            tone: "danger",
            title: t("toasts.submitOutboxFailed"),
            detail: parseBackendError(err).message,
          });
          const failed = targetDraft;
          if (failed) composeStore.setDraft((existing) => existing ?? failed);
        };
        try {
          if (!targetDraft) {
            const init = await composeApi.createDraft({
              mode: payload.replyToMailId ? "reply" : "new",
              accountId: payload.accountId,
              replyToMailId: payload.replyToMailId,
              prefillTo: payload.to,
              subject: payload.subject,
              body: payload.body,
            });
            if (!init || !current()) return;
            targetDraft = {
              ...init,
              to: payload.to.length ? payload.to : init.to,
              cc: payload.cc?.length ? payload.cc : init.cc,
              body: payload.body,
              subject: payload.subject,
            };
          }
          const { check, saved, send } = await composeApi.checkDraft(
            activeProfileId,
            targetDraft,
          );
          if (!current()) return;
          targetDraft = saved;
          const proceed = async () => {
            if (!current()) return;
            const job = await send();
            if (!job || !current()) return;
            void mailStore.reloadMessages();
            if (job.state === "scheduled") {
              toastStore.pushToast(
                {
                  tone: "success",
                  title: t("toasts.queuedScheduled", {
                    time:
                      payload.scheduledAt ?? t("toasts.scheduledFallbackTime"),
                  }),
                  detail: t("toasts.scheduledPersistsDetail"),
                },
                undoSendSeconds * 1000,
              );
              return;
            }
            showSendWindow(
              job,
              account?.shortTag,
              current,
              composeStore.setDraft,
              toastStore.pushToast,
            );
          };
          if (check.blocks?.length || check.confirmations?.length) {
            setOverlay({
              type: "send-check",
              check,
              profileId: activeProfileId,
              draft: saved,
              accept: () => void proceed().catch(recover),
            });
            return;
          }
          if (check.warnings?.length)
            toastStore.pushToast({
              tone: "warning",
              title: t("workflow.checkWarn"),
              detail: check.warnings.join("\n"),
            });
          await proceed();
        } catch (err) {
          recover(err);
        }
      })();
    },
    [
      accounts,
      current,
      activeProfileId,
      setOverlay,
      undoSendSeconds,
      mailStore,
      toastStore,
      composeStore,
    ],
  );
}
