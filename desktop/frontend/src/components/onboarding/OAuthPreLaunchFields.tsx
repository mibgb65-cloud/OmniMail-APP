import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import {
  validProxyDraft,
  type AccountProxy,
} from "../../services/accountProxyApi";
import { openSafeExternalUrl } from "../../state/desktopActions";
import { Icon } from "../common/Icon";
import { AccountProxyCollapsible } from "./AccountProxyCollapsible";

export function OAuthPrimaryConnectButton({
  verifying,
  confirmMailbox,
  isProbeReverify,
  canReopenExistingUrl,
  mailboxFormId,
  authUrl,
  accountId,
  proxy,
  emailReady,
  onStart,
}: {
  verifying: boolean;
  confirmMailbox: boolean;
  isProbeReverify: boolean;
  canReopenExistingUrl: boolean;
  mailboxFormId: string;
  authUrl: string;
  accountId?: string;
  proxy: AccountProxy;
  emailReady: boolean;
  onStart: () => void;
}) {
  const { t } = useI18n();
  const labelKey = verifying
    ? "onboarding.oauthVerifyingPill"
    : confirmMailbox
      ? "onboarding.oauthOutlookMailboxRetry"
      : isProbeReverify
        ? "onboarding.oauthReverifyBtn"
        : canReopenExistingUrl
          ? "onboarding.reopenBrowser"
          : "networkProxy.accountStartOAuth";
  return (
    <Button
      type={confirmMailbox ? "submit" : "button"}
      form={confirmMailbox ? mailboxFormId : undefined}
      className="pcm-btn-connect"
      disabled={
        verifying || (!accountId && (!validProxyDraft(proxy) || !emailReady))
      }
      onClick={() => {
        if (verifying || confirmMailbox) return;
        if (canReopenExistingUrl) void openSafeExternalUrl(authUrl);
        else onStart();
      }}
    >
      <Icon
        name={verifying || isProbeReverify ? "refresh" : "external"}
        size={14}
      />
      <span>{t(labelKey)}</span>
    </Button>
  );
}

export function OAuthPreLaunchFields({
  showEmailField,
  requiresEmail,
  email,
  emailPlaceholder,
  proxy,
  proxyOpenSignal,
  onEmailChange,
  onProxyChange,
}: {
  showEmailField: boolean;
  requiresEmail: boolean;
  email: string;
  emailPlaceholder?: string;
  proxy: AccountProxy;
  proxyOpenSignal: number;
  onEmailChange: (next: string) => void;
  onProxyChange: (next: AccountProxy) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      {showEmailField && (
        <Label className="pcm-field">
          <span className="pcm-label">
            {t(
              requiresEmail
                ? "networkProxy.accountOAuthAddressRequired"
                : "networkProxy.accountOAuthAddress",
            )}
          </span>
          <Input
            type="email"
            maxLength={160}
            placeholder={emailPlaceholder}
            value={email}
            onChange={(e) => onEmailChange(e.target.value)}
          />
        </Label>
      )}
      <AccountProxyCollapsible
        value={proxy}
        openSignal={proxyOpenSignal}
        onChange={onProxyChange}
      />
      <p className="text-xs text-muted">{t("networkProxy.accountOAuthHint")}</p>
    </>
  );
}
