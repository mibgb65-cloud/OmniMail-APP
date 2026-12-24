import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";

type Schedule = { scheduledAt: string; scheduledAtUnixMs: number };

export function useDraftSchedule() {
  const { composeStore, toastStore } = useApp();
  const { t, formatTime } = useI18n();

  return (draftId: string, schedule: Schedule | null) => {
    if (composeStore.draft?.id !== draftId) return;
    composeStore.updateDraft({
      scheduledAt: schedule?.scheduledAt,
      scheduledAtUnixMs: schedule?.scheduledAtUnixMs,
    });
    for (const toast of toastStore.toasts) {
      if (toast.scheduleDraftId === draftId) toastStore.dismissToast(toast.id);
    }
    if (schedule) {
      toastStore.pushToast({
        scheduleDraftId: draftId,
        tone: "info",
        title: t("toasts.scheduledSetTitle", {
          time: formatTime(schedule.scheduledAt),
        }),
        detail: t("toasts.scheduledSetDetail"),
      });
    }
  };
}
