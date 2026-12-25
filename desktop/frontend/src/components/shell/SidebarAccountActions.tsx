import { useI18n } from "../../i18n";
import {
  isAccountProxyUnreachable,
  resolveAccountActionOverlay,
} from "../../state/accountSyncState";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { Button } from "../ui/button";

export function SidebarAccountActions({
  account: acc,
  displayTitle,
  onCreate,
  onRename,
  onNavigate,
}: {
  account: EmailAccount;
  displayTitle: string;
  onCreate?: () => void;
  onRename: (rect: DOMRect) => void;
  onNavigate?: () => void;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const isAuth = acc.status === "auth-expired";
  if (isAuth || acc.status === "error") {
    const proxyBlocked = isAccountProxyUnreachable(acc);
    const action = t(
      proxyBlocked
        ? "networkProxy.configureAccountProxy"
        : isAuth
          ? "topbar.sidebarPillReconnect"
          : "topbar.sidebarPillDiagnose",
    );
    return (
      <>
        {acc.unreadCount > 0 && (
          <span className="account-unread-count">{acc.unreadCount}</span>
        )}
        <Tooltip label={action} placement="right">
          <Button
            variant="plain"
            className="account-issue-pill"
            aria-label={action}
            data-status={acc.status}
            onClick={(e) => {
              e.stopPropagation();
              onNavigate?.();
              workspace.setOverlay(
                proxyBlocked
                  ? {
                      type: "settings",
                      tab: "accounts",
                      accountId: acc.id,
                      focusProxy: true,
                    }
                  : resolveAccountActionOverlay(
                      acc,
                      isAuth ? "reauth" : "diagnostics",
                    ),
              );
            }}
          >
            <Icon name="alertCircle" size={16} />
          </Button>
        </Tooltip>
      </>
    );
  }
  return (
    <div className="account-row-tail">
      <div className="account-row-stats">
        {acc.status === "syncing" && (
          <span
            className="account-status-dot"
            data-status="syncing"
            aria-hidden="true"
          />
        )}
        {acc.unreadCount > 0 && (
          <span className="account-unread-count">{acc.unreadCount}</span>
        )}
      </div>
      <div className="account-actions">
        {onCreate && (
          <Tooltip label={t("folders.new")} placement="right">
            <Button
              className="account-create-btn"
              variant="plain"
              aria-label={t("sidebar.newAccountFolder", {
                name: displayTitle,
              })}
              onClick={onCreate}
            >
              <Icon name="plus" size={14} />
            </Button>
          </Tooltip>
        )}
        <Button
          variant="plain"
          className="account-rename-btn"
          aria-label={t("sidebar.renameAccountBtn")}
          onClick={(e) => {
            e.stopPropagation();
            const row = e.currentTarget.closest(".account-row");
            if (row) onRename(row.getBoundingClientRect());
          }}
        >
          <Icon name="pencil" size={12} />
        </Button>
      </div>
    </div>
  );
}
