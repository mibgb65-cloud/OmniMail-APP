import { useEffect, useEffectEvent } from "react";
import { useI18n } from "../i18n";
import { useApp } from "./AppContext";
import { AGENT_EVENT_AUTOMATION, onAgentEvent } from "./agentEventDispatch";

type Notice = { profileId: string; status: string };

export function useAutomationNotices() {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const handle = useEffectEvent(({ profileId, status }: Notice) => {
    if (
      profileId !== workspace.activeProfileId ||
      workspace.activeProfile?.locked ||
      workspace.overlay.type !== "none"
    )
      return;
    const review = status === "proposed";
    const failed = status === "failed";
    if (!review && !failed && status !== "completed") return;
    toastStore.pushToast({
      tone: review ? "info" : failed ? "warning" : "success",
      title: review
        ? t("automation.reviewToast")
        : failed
          ? t("automation.failedToast")
          : t("automation.completeToast"),
      actionLabel: t(review ? "automation.review" : "automation.runs"),
      onAction: () =>
        workspace.setOverlay((prev) =>
          prev.type === "none"
            ? {
                type: "settings",
                tab: "automation",
                automationHistory: !review,
              }
            : prev,
        ),
    });
  });
  useEffect(
    () => onAgentEvent<Notice>(AGENT_EVENT_AUTOMATION, (data) => handle(data)),
    [],
  );
}
