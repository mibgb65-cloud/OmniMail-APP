import { SettingsGroup } from "./SettingsGroup";
import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { isLocalArchiveAccount } from "../../types/account";
import {
  ACCOUNT_NAME_MAX_LEN,
  resolveConciseProviderLabel,
  resolveSidebarAccountTitle,
} from "../../utils/accountDisplay";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import { ProviderIcon } from "../common/ProviderIcon";
import {
  AccountConnectionSummary,
  AccountStatusPill,
} from "./AccountConnectionSummary";
import { AccountIdentityFields } from "./AccountIdentityFields";
import { AccountProxyCard } from "./AccountProxyCard";
import { FullHistorySyncCard } from "./FullHistorySyncCard";
import { JmapAccountCard } from "./JmapAccountCard";
import { RemoveAccountCard } from "./RemoveAccountCard";
import { StorageImportCard } from "./StorageImportCard";

export function AccountDetailView({
  accountId,
  focusProxy,
}: {
  accountId: string;
  focusProxy?: boolean;
}) {
  const { workspace, toastStore } = useApp();
  const { lang, t } = useI18n();
  const detail = workspace.accounts.find((a) => a.id === accountId);
  const [displayName, setDisplayName] = useState(() =>
    detail ? resolveSidebarAccountTitle(detail, lang) : "",
  );
  const [senderName, setSenderName] = useState(detail?.senderName ?? "");
  const [replyTo, setReplyTo] = useState(detail?.replyTo ?? "");
  const [signature, setSignature] = useState(detail?.signature ?? "");
  const [signatureHtml, setSignatureHtml] = useState(
    detail?.signatureHtml ?? "",
  );
  const [saveStatus, setSaveStatus] = useState<AsyncActionStatus>("idle");

  if (!detail) return null;
  const conciseFallback = resolveConciseProviderLabel(
    detail.provider,
    detail.email,
    lang,
  );
  const pushErr = (err: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: parseBackendError(err, lang).message,
    });

  const saveMeta = async () => {
    setSaveStatus("loading");
    const finalName =
      displayName.trim().slice(0, ACCOUNT_NAME_MAX_LEN) || conciseFallback;
    try {
      const updated = await accountApi.updateAccount({
        id: detail.id,
        name: finalName,
        shortTag: finalName.slice(0, 10),
        senderName,
        replyTo,
        signature,
        signatureHtml,
      });
      setDisplayName(finalName);
      workspace.updateAccount(detail.id, updated);
      setSaveStatus("success");
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.savedIdentitySignature"),
      });
    } catch (err) {
      setSaveStatus("error");
      pushErr(err);
    }
  };

  const makeDefault = async () => {
    try {
      await accountApi.setDefaultAccount(detail.id);
      workspace.updateSettings({ defaultSendAccountId: detail.id });
      await workspace.refreshProfilesAndAccounts();
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.setDefaultSenderDone"),
      });
    } catch (err) {
      pushErr(err);
    }
  };

  const openOverlay = workspace.setOverlay;
  const isDefault = workspace.settings.defaultSendAccountId === detail.id;
  const headerTitle = resolveSidebarAccountTitle(detail, lang);

  return (
    <>
      <div className="settings-card">
        <div className="settings-row">
          <div className="row settings-copy">
            <ProviderIcon provider={detail.provider} size={26} />
            <div>
              <div className="settings-section-title">{headerTitle}</div>
              <AccountConnectionSummary account={detail} />
            </div>
          </div>
          <div className="settings-actions">
            <AccountStatusPill account={detail} />
            {!isDefault && detail.sendMode !== "receive-only" && (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => void makeDefault()}
              >
                {t("settings.setAsDefaultSender")}
              </Button>
            )}
          </div>
        </div>

        <AccountIdentityFields
          detail={detail}
          conciseFallback={conciseFallback}
          displayName={displayName}
          senderName={senderName}
          replyTo={replyTo}
          signature={signature}
          signatureHtml={signatureHtml}
          saveStatus={saveStatus}
          onDisplayNameChange={setDisplayName}
          onSenderNameChange={setSenderName}
          onReplyToChange={setReplyTo}
          onSignatureChange={(next) => {
            setSignature(next.signature);
            setSignatureHtml(next.signatureHtml);
          }}
          onResetSaveStatus={() => setSaveStatus("idle")}
          onSave={() => void saveMeta()}
          onOpenOverlay={openOverlay}
        />
      </div>

      {detail.protocol === "jmap" && <JmapAccountCard account={detail} />}
      <StorageImportCard accountId={detail.id} />
      {!isLocalArchiveAccount(detail) && (
        <>
          <SettingsGroup
            key={detail.id}
            title={t("settings.proxyGroup")}
            icon="globe"
            defaultOpen={focusProxy}
          >
            <AccountProxyCard
              key={detail.id}
              account={detail}
              focus={focusProxy}
            />
          </SettingsGroup>
          <SettingsGroup title={t("settings.historyGroup")} icon="clock">
            <FullHistorySyncCard accountId={detail.id} />
          </SettingsGroup>
        </>
      )}
      <RemoveAccountCard
        onRemove={() =>
          openOverlay({
            type: "danger-confirm",
            kind: "remove-account",
            targetId: detail.id,
            targetLabel: headerTitle,
          })
        }
      />
    </>
  );
}
