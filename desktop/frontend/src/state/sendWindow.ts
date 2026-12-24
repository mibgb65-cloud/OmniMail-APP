import { t } from "../i18n";
import { composeApi, parseBackendError } from "../services/backendClient";
import type { ComposeDraftState } from "../types/settings";
import type { useToasts } from "./useToasts";

export function showSendWindow(
  job: { id: string; notBeforeAt: number; state: string },
  account: string | undefined,
  current: () => boolean,
  restore: (draft: ComposeDraftState) => void,
  pushToast: ReturnType<typeof useToasts>["pushToast"],
) {
  const remaining = job.notBeforeAt - Date.now();
  if (job.state !== "undo_pending" || !(remaining > 0)) return;
  let acted = false;
  const choose = async (action: "now" | "undo") => {
    if (acted || !current() || Date.now() >= job.notBeforeAt) return;
    acted = true;
    try {
      if (action === "now") {
        await composeApi.sendNow(job.id);
        return;
      }
      const restored = await composeApi.undoSend(job.id);
      if (!current()) return;
      if (restored) restore(restored);
      pushToast({ tone: "info", title: t("toasts.undoRestoredDraft") });
    } catch (err) {
      if (!current()) return;
      pushToast({
        tone: "warning",
        title: t(
          action === "now" ? "toasts.sendNowFailed" : "toasts.undoFailedTitle",
        ),
        detail: parseBackendError(err).message,
      });
    }
  };
  pushToast(
    {
      tone: "info",
      title: t("toasts.queuedOutbox", {
        account: account ?? t("toasts.defaultMailboxFallback"),
      }),
      actionLabel: t("toasts.undoSendAction"),
      onAction: () => void choose("undo"),
      sendWindow: {
        jobId: job.id,
        deadline: job.notBeforeAt,
        sendNow: () => void choose("now"),
      },
    },
    remaining,
  );
}
