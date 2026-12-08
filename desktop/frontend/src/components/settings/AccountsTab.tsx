import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isLocalArchiveAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { AccountDetailView } from "./AccountDetailView";
import { MuseAccountsSection } from "./MuseAccountsSection";
import { OAuthClientIdCard } from "./OAuthClientIdCard";
import { WorkBuddyAccountsSection } from "./WorkBuddyAccountsSection";

export function AccountsTab({
  selectedAccountId,
  focusProxy,
  onSelectAccount,
}: {
  selectedAccountId?: string;
  focusProxy?: boolean;
  onSelectAccount: (id?: string) => void;
}) {
  const { workspace } = useApp();
  const { lang, t, formatTime } = useI18n();

  if (
    selectedAccountId &&
    workspace.accounts.some((a) => a.id === selectedAccountId)
  ) {
    return (
      <AccountDetailView
        accountId={selectedAccountId}
        focusProxy={focusProxy}
        onBack={() => onSelectAccount(undefined)}
      />
    );
  }

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      <div className="row-between">
        <div>
          <strong style={{ fontSize: 15 }}>
            {t("settings.accountsHeading", {
              count: workspace.accounts.length,
            })}
          </strong>
          <div className="text-xs text-muted">{t("settings.accountsDesc")}</div>
        </div>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          onClick={() => workspace.setOverlay({ type: "add-account" })}
        >
          <Icon name="plus" size={14} /> {t("settings.addAccountBtn")}
        </button>
      </div>

      {workspace.accounts.map((acc) => (
        <div
          key={acc.id}
          className="settings-card"
          style={{ cursor: "pointer" }}
          onClick={() => onSelectAccount(acc.id)}
        >
          <div className="row-between">
            <div className="row" style={{ gap: 12 }}>
              <ProviderIcon provider={acc.provider} size={30} />
              <div>
                <div className="row" style={{ gap: 6 }}>
                  <strong style={{ fontSize: 14 }}>
                    {resolveSidebarAccountTitle(acc, lang)}
                  </strong>
                  {isLocalArchiveAccount(acc) ? (
                    <span className="pill pill-neutral">
                      {t("mailImport.localArchiveBadge")}
                    </span>
                  ) : acc.sendMode === "receive-only" ? (
                    <span className="pill pill-warning">
                      {t(
                        acc.protocol === "jmap"
                          ? "jmap.receiveOnlyBadge"
                          : "onboarding.oauthOutlookReceiveOnlyBadge",
                      )}
                    </span>
                  ) : (
                    workspace.settings.defaultSendAccountId === acc.id && (
                      <span className="pill pill-accent">
                        {t("settings.defaultSendBadge")}
                      </span>
                    )
                  )}
                  {acc.sendMode === "graph" && (
                    <span className="pill pill-neutral">
                      {t("onboarding.oauthOutlookGraphBadge")}
                    </span>
                  )}
                  {acc.proxyMode === "custom" && (
                    <span className="pill pill-neutral">
                      {t("networkProxy.accountCustom")}
                    </span>
                  )}
                  {acc.proxyMode === "off" && (
                    <span className="pill pill-neutral">
                      {t("networkProxy.accountOff")}
                    </span>
                  )}
                  {acc.status === "error" && (
                    <span className="pill pill-danger">
                      {t(
                        acc.lastError?.includes("[ERR_PROXY_UNREACHABLE]")
                          ? "networkProxy.accountPaused"
                          : "sidebar.statusError",
                      )}
                    </span>
                  )}
                </div>
                <div className="text-xs text-muted">
                  {t("settings.accountRowSub", {
                    email: acc.email,
                    lastSynced: formatTime(acc.lastSyncedAt),
                    size: acc.storageMb,
                  })}
                </div>
              </div>
            </div>
            <div className="row" style={{ gap: 6 }}>
              {acc.authMode === "oauth" &&
                (acc.status === "auth-expired" ||
                  acc.sendMode === "receive-only" ||
                  acc.sendMode === "graph") && (
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      workspace.setOverlay({
                        type: "oauth-flow",
                        provider: acc.provider,
                        stage: "waiting",
                        accountId: acc.id,
                      });
                    }}
                  >
                    {t("settings.reauthorizeOAuthBtn")}
                  </button>
                )}
              {!isLocalArchiveAccount(acc) && (
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={(e) => {
                    e.stopPropagation();
                    workspace.setOverlay({
                      type: "diagnostics",
                      accountId: acc.id,
                    });
                  }}
                >
                  {t("settings.diagnoseBtn")}
                </button>
              )}
              <Icon name="chevronRight" size={15} />
            </div>
          </div>
        </div>
      ))}

      <WorkBuddyAccountsSection />
      <OAuthClientIdCard
        key={`${workspace.settings.oauthOutlookClientId ?? ""}|${workspace.settings.oauthGoogleClientId ?? ""}`}
      />
      <MuseAccountsSection />
    </div>
  );
}
