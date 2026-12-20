import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Kbd } from "../ui/kbd";
import { useState } from "react";
import { SendTestNotification } from "../../../bindings/omnimail/desktopservice";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import { formatPlatformShortcut, isMacClient } from "../../utils/platform";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";

export function DesktopExtrasModal({ tab }: { tab: "tray" | "notifications" }) {
  const { workspace, composeStore, triggerSyncAll } = useApp();
  const { t } = useI18n();
  const [sending, setSending] = useState(false);
  const [feedback, setFeedback] = useState<{
    message: string;
    error: boolean;
  }>();
  const totalUnread = workspace.accounts.reduce(
    (sum, a) => sum + a.unreadCount,
    0,
  );

  async function sendTestNotification() {
    if (!isWailsDesktop()) {
      setFeedback({
        error: true,
        message: t("overlays.extrasDesktopOnlyHint"),
      });
      return;
    }

    setSending(true);
    setFeedback(undefined);
    try {
      await SendTestNotification();
      setFeedback({
        error: false,
        message: t("overlays.extrasSubmittedHint"),
      });
    } catch (err) {
      setFeedback({
        error: true,
        message: t("overlays.extrasFailedPrefix", {
          error: parseBackendError(err).message,
        }),
      });
    } finally {
      setSending(false);
    }
  }

  return (
    <ModalShell
      heading={t("overlays.extrasHeading")}
      subtitle={t("overlays.extrasSubtitle")}
      maxWidth={520}
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <div className="row" style={{ gap: 6 }}>
            <Button
              variant={tab === "tray" ? "default" : "secondary"}
              size="sm"
              onClick={() =>
                workspace.setOverlay({ type: "desktop-extras", tab: "tray" })
              }
            >
              {t("overlays.extrasTrayTab")}
            </Button>
            <Button
              variant={tab === "notifications" ? "default" : "secondary"}
              size="sm"
              onClick={() =>
                workspace.setOverlay({
                  type: "desktop-extras",
                  tab: "notifications",
                })
              }
            >
              {t("overlays.extrasNotificationsTab")}
            </Button>
          </div>
          <Button onClick={() => workspace.setOverlay({ type: "none" })}>
            {t("common.close")}
          </Button>
        </>
      }
    >
      {tab === "tray" ? (
        <div className="settings-card" style={{ gap: 6 }}>
          <div className="row-between" style={{ marginBottom: 4 }}>
            <strong style={{ fontSize: 13 }}>
              {t("overlays.extrasTrayCardTitle")}
            </strong>
            <Badge variant="success">
              {t("overlays.extrasTrayOnlineBadge", {
                accounts: workspace.accounts.length,
                unread: totalUnread,
              })}
            </Badge>
          </div>
          <Button
            variant="plain"
            className="context-menu-item"
            onClick={() => {
              workspace.setOverlay({ type: "none" });
              composeStore.openNewCompose();
            }}
          >
            <span className="row">
              <Icon name="pen" size={14} /> {t("overlays.extrasQuickCompose")}
            </span>
            <Kbd>{formatPlatformShortcut("Ctrl N", isMacClient())}</Kbd>
          </Button>
          <Button
            variant="plain"
            className="context-menu-item"
            onClick={() => {
              workspace.setOverlay({ type: "none" });
              triggerSyncAll();
            }}
          >
            <span className="row">
              <Icon name="refresh" size={14} /> {t("overlays.extrasSyncAllNow")}
            </span>
          </Button>
          <Button
            variant="plain"
            className="context-menu-item"
            onClick={() =>
              workspace.setOverlay({ type: "profile-manage", mode: "switch" })
            }
          >
            <span className="row">
              <Icon name="users" size={14} />{" "}
              {t("overlays.extrasSwitchProfile")}
            </span>
          </Button>
        </div>
      ) : (
        <div className="settings-card">
          <div className="row-between">
            <strong style={{ fontSize: 14 }}>
              {t("overlays.extrasInAppNotifyTitle")}
            </strong>
            <Badge
              variant="base"
              className={`${
                workspace.settings.showDesktopNotifications
                  ? "pill-success"
                  : "pill-warning"
              }`}
            >
              {workspace.settings.showDesktopNotifications
                ? t("common.enabled")
                : t("common.disabled")}
            </Badge>
          </div>
          <div className="text-xs text-muted" style={{ lineHeight: 1.65 }}>
            {t("overlays.extrasInAppNotifyDesc")}
          </div>
          <div className="row">
            <Button
              size="sm"
              disabled={sending}
              aria-busy={sending}
              onClick={() => void sendTestNotification()}
            >
              <Icon name="bell" size={14} />
              {sending
                ? t("overlays.extrasSendingBtn")
                : t("overlays.extrasSendTestBtn")}
            </Button>
          </div>
          {feedback && (
            <div
              className="text-xs"
              role={feedback.error ? "alert" : "status"}
              style={{
                color: feedback.error
                  ? "var(--status-danger)"
                  : "var(--text-muted)",
              }}
            >
              {feedback.message}
            </div>
          )}
        </div>
      )}
    </ModalShell>
  );
}
