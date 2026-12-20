import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import { isLocalArchiveAccount, type EmailAccount } from "../../types/account";
import type { OverlayModal } from "../../types/ui";
import { ACCOUNT_NAME_MAX_LEN } from "../../utils/accountDisplay";
import {
  AsyncActionButton,
  type AsyncActionStatus,
} from "../common/AsyncActionButton";
import { SignatureEditor } from "./SignatureEditor";

export function AccountIdentityFields({
  detail,
  conciseFallback,
  displayName,
  senderName,
  replyTo,
  signature,
  signatureHtml,
  saveStatus,
  onDisplayNameChange,
  onSenderNameChange,
  onReplyToChange,
  onSignatureChange,
  onResetSaveStatus,
  onSave,
  onOpenOverlay,
}: {
  detail: EmailAccount;
  conciseFallback: string;
  displayName: string;
  senderName: string;
  replyTo: string;
  signature: string;
  signatureHtml: string;
  saveStatus: AsyncActionStatus;
  onDisplayNameChange: (next: string) => void;
  onSenderNameChange: (next: string) => void;
  onReplyToChange: (next: string) => void;
  onSignatureChange: (next: {
    signature: string;
    signatureHtml: string;
  }) => void;
  onResetSaveStatus: () => void;
  onSave: () => void;
  onOpenOverlay: (overlay: OverlayModal) => void;
}) {
  const { t } = useI18n();
  const isLocalArchive = isLocalArchiveAccount(detail);
  return (
    <>
      <div className="settings-row">
        <SettingDescription
          heading={
            <Label htmlFor="account-display-name">
              {t("settings.accountDisplayNameLabel")}
            </Label>
          }
          desc={t("settings.accountDisplayNameHint")}
        />
        <Input
          id="account-display-name"
          maxLength={ACCOUNT_NAME_MAX_LEN}
          value={displayName}
          onChange={(e) =>
            onDisplayNameChange(e.target.value.slice(0, ACCOUNT_NAME_MAX_LEN))
          }
          placeholder={conciseFallback}
        />
      </div>
      <div className="settings-row">
        <SettingDescription
          heading={
            <Label htmlFor="account-sender-name">
              {t("settings.senderDisplayName")}
            </Label>
          }
          desc={t("settings.senderDisplayNameHint")}
        />
        <Input
          id="account-sender-name"
          value={senderName}
          placeholder={t("settings.senderPlaceholder")}
          onChange={(e) => onSenderNameChange(e.target.value)}
        />
      </div>
      <div className="settings-row">
        <SettingDescription
          heading={
            <Label htmlFor="account-reply-to">
              {t("settings.defaultReplyTo")}
            </Label>
          }
          desc={t("settings.defaultReplyToHint")}
        />
        <Input
          id="account-reply-to"
          value={replyTo}
          onChange={(e) => onReplyToChange(e.target.value)}
          placeholder={detail.email}
        />
      </div>

      <div className="settings-field">
        <span className="settings-field-title">
          {t("settings.signatureTemplate")}
        </span>
        <SignatureEditor
          editorKey={`account-detail-${detail.id}`}
          signature={signature}
          signatureHtml={signatureHtml}
          ariaLabel={t("settings.signatureTemplate")}
          onChange={onSignatureChange}
        />
      </div>

      <div className="settings-row settings-save-bar">
        <div className="text-xs text-muted">{t("settings.renameQuickTip")}</div>
        <div className="settings-actions">
          {!isLocalArchive &&
            (detail.authMode === "oauth" ? (
              <Button
                variant="secondary"
                size="sm"
                onClick={() =>
                  onOpenOverlay({
                    type: "oauth-flow",
                    provider: detail.provider,
                    stage: "waiting",
                    accountId: detail.id,
                  })
                }
              >
                {t("settings.reauthorizeOAuthBtn")}
              </Button>
            ) : (
              detail.protocol !== "jmap" && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() =>
                    onOpenOverlay({
                      type: "account-server",
                      accountId: detail.id,
                    })
                  }
                >
                  {t("settings.editServerParams")}
                </Button>
              )
            ))}
          {!isLocalArchive && (
            <Button
              variant="secondary"
              size="sm"
              onClick={() =>
                onOpenOverlay({ type: "diagnostics", accountId: detail.id })
              }
            >
              {t("settings.connDiagnostics")}
            </Button>
          )}
          <AsyncActionButton
            size="sm"
            status={saveStatus}
            idleLabel={t("settings.saveIdentityIdle")}
            loadingLabel={t("settings.saveIdentityLoading")}
            successLabel={t("settings.saveIdentitySuccess")}
            errorLabel={t("settings.saveIdentityError")}
            onSuccessHoldEnd={onResetSaveStatus}
            onClick={onSave}
          />
        </div>
      </div>
    </>
  );
}
