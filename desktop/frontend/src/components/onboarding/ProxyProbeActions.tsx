import { useI18n } from "../../i18n";
import type {
  ConnectionTestReport,
  OAuthActionKind,
} from "../../services/backendClient";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";
import type { OverlayModal } from "../../types/ui";
import { Icon } from "../common/Icon";

export const proxySettingsOverlay = {
  type: "settings",
  tab: "sync",
  focusProxy: true,
} satisfies OverlayModal;

export function needsProxyAction(
  report?: ConnectionTestReport | null,
  action?: OAuthActionKind,
) {
  return (
    action === "configure_proxy" ||
    (!report?.ok &&
      (report?.errorCode === "ERR_CONN_FAILED" ||
        report?.errorCode === "ERR_PROXY_UNREACHABLE"))
  );
}

export function taskNeedsProxyAction(
  task: Pick<AccountConnectTask, "report" | "draft">,
) {
  return needsProxyAction(
    task.report,
    task.draft?.kind === "oauth" ? task.draft.actionKind : undefined,
  );
}

export function ProxyProbeActions({
  onConfigure,
  onOAuth,
}: {
  onConfigure?: () => void;
  onOAuth?: () => void;
}) {
  const { t } = useI18n();
  if (!onConfigure && !onOAuth) return null;
  return (
    <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
      {onConfigure && (
        <button type="button" className="btn btn-primary" onClick={onConfigure}>
          {t("networkProxy.configure")} <Icon name="arrowRight" size={14} />
        </button>
      )}
      {onOAuth && (
        <button type="button" className="btn pcm-btn-back" onClick={onOAuth}>
          {t("networkProxy.useOAuth")}
        </button>
      )}
    </div>
  );
}
