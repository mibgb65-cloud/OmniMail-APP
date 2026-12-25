import { useEffect, useEffectEvent } from "react";
import { useI18n } from "../i18n";
import { useApp } from "./AppContext";
import { AGENT_EVENT_AUTOMATION, onAgentEvent } from "./agentEventDispatch";

type Notice = {
  profileId: string;
  status: string;
  proposalId?: string;
  notification?: string;
};

export function useAutomationNotices() {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const handle = useEffectEvent(
    ({ profileId, status, notification, proposalId }: Notice) => {
      if (
        profileId !== workspace.activeProfileId ||
        workspace.activeProfile?.locked ||
        (workspace.overlay.type !== "none" && !notification)
      )
        return;
      const review = status === "proposed";
      const failed = status === "failed";
      const waiting = status.startsWith("waiting_");
      if (!waiting && !review && !failed && status !== "completed") return;
      toastStore.pushToast({
        tone: review || waiting ? "info" : failed ? "warning" : "success",
        title:
          notification ||
          (waiting
            ? t("omni.waiting")
            : review
              ? t("automation.reviewToast")
              : failed
                ? t("automation.failedToast")
                : t("automation.completeToast")),
        actionLabel:
          workspace.overlay.type === "none"
            ? t(review ? "automation.review" : "automation.runs")
            : undefined,
        onAction: () =>
          workspace.setOverlay((prev) =>
            prev.type === "none"
              ? {
                  type: "settings",
                  tab: "automation",
                  automationHistory: !review,
                  automationSeed:
                    review && proposalId ? { reviewId: proposalId } : undefined,
                }
              : prev,
          ),
      });
    },
  );
  useEffect(
    () => onAgentEvent<Notice>(AGENT_EVENT_AUTOMATION, (data) => handle(data)),
    [],
  );
}
