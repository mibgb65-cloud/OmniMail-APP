import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { JmapStatusBadge } from "../common/jmap/JmapStatusBadge";
import { ToggleSwitch } from "../common/ModalShell";

export function JmapAccountCard({ account }: { account: EmailAccount }) {
  const { t } = useI18n();
  const { workspace, toastStore } = useApp();
  async function toggle(next: boolean) {
    try {
      const updated = await accountApi.updateAccount({
        id: account.id,
        imapIdle: next,
      });
      workspace.updateAccount(account.id, updated);
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    }
  }
  return (
    <section className="settings-card jmap-account-card">
      <div className="settings-row settings-section-head">
        <h3 className="settings-section-title">{t("jmap.title")}</h3>
        <Button
          variant="secondary"
          size="sm"
          onClick={() =>
            workspace.setOverlay({
              type: "account-server",
              accountId: account.id,
            })
          }
        >
          {t("jmap.edit")}
        </Button>
      </div>
      <div className="text-xs text-muted jmap-endpoint">
        {t("jmap.session")}: {account.jmapSessionUrl || t("jmap.autoDiscovery")}
      </div>
      <div className="text-xs text-muted">
        {t(
          account.sendMode === "receive-only"
            ? "jmap.receiveOnly"
            : "jmap.submission",
        )}
      </div>
      <div className="settings-row">
        <span className="settings-field-title">{t("jmap.pushToggle")}</span>
        <ToggleSwitch
          checked={account.imapIdle}
          ariaLabel={t("jmap.pushToggle")}
          onChange={(next) => void toggle(next)}
        />
      </div>
      <div className="row jmap-health">
        <JmapStatusBadge state={account.jmapPushState} detailed />
        {account.jmapEmailState && (
          <span className="text-xs text-muted">
            {t("jmap.state", { state: account.jmapEmailState.slice(0, 16) })}
          </span>
        )}
      </div>
    </section>
  );
}
