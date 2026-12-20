import { SettingDescription } from "./SettingDescription";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isLocalArchiveAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { AccountDetailView } from "./AccountDetailView";
import { MuseAccountsSection } from "./MuseAccountsSection";
import { SettingsGroup } from "./SettingsGroup";
import { OAuthClientIdCard } from "./OAuthClientIdCard";
import { WorkBuddyAccountsSection } from "./WorkBuddyAccountsSection";

export function AccountsTab({
  selectedAccountId,
  focusProxy,
  onSelectAccount,
}: {
  selectedAccountId?: string;
  focusProxy?: boolean;
  onSelectAccount: (id: string) => void;
}) {
  const { workspace } = useApp();
  const { lang, t, formatTime } = useI18n();

  if (selectedAccountId) {
    return (
      <AccountDetailView
        accountId={selectedAccountId}
        focusProxy={focusProxy}
      />
    );
  }

  return (
    <>
      <section className="settings-card">
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.accountsHeading", {
              count: workspace.accounts.length,
            })}
            desc={t("settings.accountsDesc")}
          />
          <Button
            size="sm"
            onClick={() => workspace.setOverlay({ type: "add-account" })}
          >
            <Icon name="plus" size={14} /> {t("settings.addAccountBtn")}
          </Button>
        </div>

        {workspace.accounts.map((acc) => (
          <div key={acc.id} className="settings-row settings-account-row">
            <Button
              variant="plain"
              className="settings-account-open"
              onClick={() => onSelectAccount(acc.id)}
            >
              <ProviderIcon provider={acc.provider} size={26} />
              <span>
                <span className="settings-item-title">
                  <strong className="settings-field-title">
                    {resolveSidebarAccountTitle(acc, lang)}
                  </strong>
                  {isLocalArchiveAccount(acc) ? (
                    <Badge>{t("mailImport.localArchiveBadge")}</Badge>
                  ) : acc.sendMode === "receive-only" ? (
                    <Badge variant="warning">
                      {t(
                        acc.protocol === "jmap"
                          ? "jmap.receiveOnlyBadge"
                          : "onboarding.oauthOutlookReceiveOnlyBadge",
                      )}
                    </Badge>
                  ) : (
                    workspace.settings.defaultSendAccountId === acc.id && (
                      <Badge variant="accent">
                        {t("settings.defaultSendBadge")}
                      </Badge>
                    )
                  )}
                  {acc.sendMode === "graph" && (
                    <Badge>{t("onboarding.oauthOutlookGraphBadge")}</Badge>
                  )}
                  {acc.proxyMode === "custom" && (
                    <Badge>{t("networkProxy.accountCustom")}</Badge>
                  )}
                  {acc.proxyMode === "off" && (
                    <Badge>{t("networkProxy.accountOff")}</Badge>
                  )}
                  {acc.status === "error" && (
                    <Badge variant="destructive">
                      {t(
                        acc.lastError?.includes("[ERR_PROXY_UNREACHABLE]")
                          ? "networkProxy.accountPaused"
                          : "sidebar.statusError",
                      )}
                    </Badge>
                  )}
                </span>
                <span className="text-xs text-muted settings-field-description">
                  {t("settings.accountRowSub", {
                    email: acc.email,
                    lastSynced: formatTime(acc.lastSyncedAt),
                    size: acc.storageMb,
                  })}
                </span>
              </span>
            </Button>
            <div className="settings-actions">
              {acc.authMode === "oauth" &&
                (acc.status === "auth-expired" ||
                  acc.sendMode === "receive-only" ||
                  acc.sendMode === "graph") && (
                  <Button
                    size="sm"
                    onClick={() => {
                      workspace.setOverlay({
                        type: "oauth-flow",
                        provider: acc.provider,
                        stage: "waiting",
                        accountId: acc.id,
                      });
                    }}
                  >
                    {t("settings.reauthorizeOAuthBtn")}
                  </Button>
                )}
              {!isLocalArchiveAccount(acc) && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => {
                    workspace.setOverlay({
                      type: "diagnostics",
                      accountId: acc.id,
                    });
                  }}
                >
                  {t("settings.diagnoseBtn")}
                </Button>
              )}
              <Icon name="chevronRight" size={15} />
            </div>
          </div>
        ))}
      </section>
      <WorkBuddyAccountsSection />
      <SettingsGroup title={t("settings.oauthByoTitle")} icon="shield">
        <OAuthClientIdCard
          key={`${workspace.settings.oauthOutlookClientId ?? ""}|${workspace.settings.oauthGoogleClientId ?? ""}`}
        />
      </SettingsGroup>
      <MuseAccountsSection />
    </>
  );
}
