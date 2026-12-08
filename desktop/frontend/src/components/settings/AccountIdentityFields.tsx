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
      <div className="adv-identity-grid">
        <label className="text-xs text-muted">
          <span>{t("settings.accountDisplayNameLabel")}</span>
          <input
            className="input"
            style={{ marginTop: 4 }}
            maxLength={ACCOUNT_NAME_MAX_LEN}
            value={displayName}
            onChange={(e) =>
              onDisplayNameChange(e.target.value.slice(0, ACCOUNT_NAME_MAX_LEN))
            }
            placeholder={conciseFallback}
          />
          <span className="adv-field-hint">
            {t("settings.accountDisplayNameHint")}
          </span>
        </label>
        <label className="text-xs text-muted">
          <span>{t("settings.senderDisplayName")}</span>
          <input
            className="input"
            style={{ marginTop: 4 }}
            value={senderName}
            onChange={(e) => onSenderNameChange(e.target.value)}
          />
          <span className="adv-field-hint">
            {t("settings.senderDisplayNameHint")}
          </span>
        </label>
        <label className="text-xs text-muted">
          <span>{t("settings.defaultReplyTo")}</span>
          <input
            className="input"
            style={{ marginTop: 4 }}
            value={replyTo}
            onChange={(e) => onReplyToChange(e.target.value)}
            placeholder={detail.email}
          />
          <span className="adv-field-hint">
            {t("settings.defaultReplyToHint")}
          </span>
        </label>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
        <span className="text-xs text-muted">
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

      <div className="row-between" style={{ flexWrap: "wrap", gap: 8 }}>
        <div className="text-xs text-muted">{t("settings.renameQuickTip")}</div>
        <div className="row" style={{ gap: 8 }}>
          {!isLocalArchive &&
            (detail.authMode === "oauth" ? (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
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
              </button>
            ) : (
              detail.protocol !== "jmap" && (
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() =>
                    onOpenOverlay({
                      type: "account-server",
                      accountId: detail.id,
                    })
                  }
                >
                  {t("settings.editServerParams")}
                </button>
              )
            ))}
          {!isLocalArchive && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() =>
                onOpenOverlay({ type: "diagnostics", accountId: detail.id })
              }
            >
              {t("settings.connDiagnostics")}
            </button>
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
