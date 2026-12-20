import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { JmapStatusBadge } from "../common/jmap/JmapStatusBadge";

export function JmapSyncAccountRow({
  account,
  showName = false,
}: {
  account: EmailAccount;
  showName?: boolean;
}) {
  const { t, lang } = useI18n();
  const { triggerSyncAccount, toastStore } = useApp();
  const fallback =
    account.jmapPushState === "polling_fallback" ||
    account.jmapPushState === "reconnecting";
  return (
    <div className="jmap-sync-row">
      {showName && (
        <span className="truncate">
          {resolveSidebarAccountTitle(account, lang)}
        </span>
      )}
      <JmapStatusBadge state={account.jmapPushState} />
      {fallback && account.imapIdle && (
        <Button
          variant="plain"
          className="ssp-btn-secondary"
          onClick={() =>
            void accountApi.reconnectJmap(account.id).catch((err: unknown) =>
              toastStore.pushToast({
                tone: "danger",
                title: parseBackendError(err).message,
              }),
            )
          }
        >
          {t("jmap.reconnect")}
        </Button>
      )}
      {showName && (
        <Button
          variant="plain"
          className="ssp-btn-secondary"
          onClick={() => triggerSyncAccount(account.id)}
        >
          {t("jmap.syncNow")}
        </Button>
      )}
    </div>
  );
}
