import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { MAX_VISIBLE_DOCK_CARDS } from "../../state/useAccountConnectStore";
import { Icon } from "../common/Icon";
import { ConnectSyncDockCard } from "./ConnectSyncDockCard";
import { proxySettingsOverlay } from "./ProxyProbeActions";

export function ConnectSyncDock({ inline = false }: { inline?: boolean } = {}) {
  const { workspace, connectStore, composeStore } = useApp();
  const { t } = useI18n();
  const [showAll, setShowAll] = useState(false);

  const tasks = connectStore.tasks;
  if (tasks.length === 0) return null;

  const hasComposeDock = Boolean(composeStore.draft?.minimized);
  const canCollapse = tasks.length > MAX_VISIBLE_DOCK_CARDS;
  const expanded = canCollapse && showAll;
  const visibleTasks = expanded ? tasks : tasks.slice(-MAX_VISIBLE_DOCK_CARDS);
  const hiddenCount = tasks.length - visibleTasks.length;

  return (
    <section
      className={
        inline
          ? "connect-sync-dock ob-sync"
          : "connect-sync-dock floating-surface"
      }
      aria-label={t("onboarding.connectDockRegionAria")}
      data-has-compose-dock={hasComposeDock ? "true" : undefined}
    >
      {visibleTasks.map((task) => (
        <ConnectSyncDockCard
          key={task.id}
          task={task}
          onDismiss={connectStore.dismissTask}
          onExpandFailed={connectStore.expandFailedTask}
          onConfigureProxy={() => {
            if (task.accountId) {
              workspace.setOverlay({
                type: "settings",
                tab: "accounts",
                accountId: task.accountId,
                focusProxy: true,
              });
              return;
            }
            if (task.draft?.kind === "oauth" && task.draft.accountId) {
              workspace.setOverlay({
                type: "settings",
                tab: "accounts",
                accountId: task.draft.accountId,
                focusProxy: true,
              });
              return;
            }
            if (
              task.draft &&
              "proxy" in task.draft &&
              task.draft.proxy?.mode === "custom"
            ) {
              connectStore.expandFailedTask(task.id);
              return;
            }
            workspace.setOverlay(proxySettingsOverlay);
          }}
          onRetrySync={connectStore.retrySyncIssue}
          onViewDetails={(accountId) =>
            workspace.setOverlay({ type: "diagnostics", accountId })
          }
          onPauseDismiss={connectStore.pauseAutoDismiss}
          onResumeDismiss={connectStore.resumeAutoDismiss}
        />
      ))}
      {canCollapse && (
        <Button
          variant="plain"
          className="connect-sync-dock-overflow"
          aria-expanded={expanded}
          onClick={() => setShowAll((prev) => !prev)}
        >
          <Icon name={expanded ? "chevronDown" : "chevronUp"} size={13} />
          <span>
            {expanded
              ? t("onboarding.connectDockOverflowCollapse")
              : t("onboarding.connectDockOverflowExpand", {
                  count: hiddenCount,
                })}
          </span>
        </Button>
      )}
    </section>
  );
}
