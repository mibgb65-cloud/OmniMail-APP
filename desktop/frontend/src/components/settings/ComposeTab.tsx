import { useState } from "react";
import { useI18n } from "../../i18n";
import { accountApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import {
  AsyncActionButton,
  type AsyncActionStatus,
} from "../common/AsyncActionButton";
import { CustomSelect } from "../common/CustomSelect";
import { ToggleSwitch } from "../common/ModalShell";
import { ProviderIcon } from "../common/ProviderIcon";
import { SignatureEditor } from "./SignatureEditor";
import { SwitchRow } from "./SwitchRow";

function ComposeSignatureCard({ activeAcc }: { activeAcc: EmailAccount }) {
  const { workspace, toastStore } = useApp();
  const { lang, t } = useI18n();
  const [draftSig, setDraftSig] = useState(activeAcc.signature);
  const [draftSigHtml, setDraftSigHtml] = useState(
    activeAcc.signatureHtml ?? "",
  );
  const [saveStatus, setSaveStatus] = useState<AsyncActionStatus>("idle");

  const handleSave = async () => {
    setSaveStatus("loading");
    try {
      const updated = await accountApi.updateAccount({
        id: activeAcc.id,
        signature: draftSig,
        signatureHtml: draftSigHtml,
      });
      workspace.updateAccount(activeAcc.id, updated);
      setSaveStatus("success");
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.savedSignatureConfig"),
      });
    } catch (err) {
      setSaveStatus("error");
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err, lang).message,
      });
    }
  };

  return (
    <div className="settings-card">
      <div className="row-between">
        <strong style={{ fontSize: 14 }}>
          {t("settings.defaultAccountSignatureHeading", {
            tag: resolveSidebarAccountTitle(activeAcc, lang),
          })}
        </strong>
        <ToggleSwitch
          checked={workspace.settings.autoAppendSignature}
          ariaLabel={t("settings.autoAppendSignatureAria")}
          onChange={(v) => workspace.updateSettings({ autoAppendSignature: v })}
        />
      </div>
      <SignatureEditor
        editorKey={`compose-tab-${activeAcc.id}`}
        signature={draftSig}
        signatureHtml={draftSigHtml}
        ariaLabel={t("settings.defaultSignatureAria")}
        onChange={({ signature, signatureHtml }) => {
          setDraftSig(signature);
          setDraftSigHtml(signatureHtml);
          if (saveStatus !== "idle") setSaveStatus("idle");
        }}
      />
      <div style={{ alignSelf: "flex-end" }}>
        <AsyncActionButton
          size="sm"
          status={saveStatus}
          idleLabel={t("settings.saveSignatureBtn")}
          loadingLabel={t("settings.saveSignatureLoading")}
          successLabel={t("settings.saveSignatureSuccess")}
          errorLabel={t("settings.saveSignatureError")}
          onSuccessHoldEnd={() => setSaveStatus("idle")}
          onClick={() => void handleSave()}
        />
      </div>
    </div>
  );
}

export function ComposeTab() {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const s = workspace.settings;
  const activeAcc =
    workspace.accounts.find((a) => a.id === s.defaultSendAccountId) ??
    workspace.accounts[0];

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
      <div className="settings-card">
        <strong style={{ fontSize: 14 }}>
          {t("settings.composeSafetyHeading")}
        </strong>
        <div className="settings-row">
          <div>
            <div style={{ fontSize: 13, fontWeight: 600 }}>
              {t("settings.defaultSendAccountTitle")}
            </div>
            <div className="text-xs text-muted">
              {t("settings.defaultSendAccountDesc")}
            </div>
          </div>
          <CustomSelect
            showSublabelInTrigger
            value={s.defaultSendAccountId}
            ariaLabel={t("settings.defaultSendAccountTitle")}
            minMenuWidth={280}
            style={{ maxWidth: 360 }}
            options={workspace.accounts
              .filter((acc) => acc.sendMode !== "receive-only")
              .map((acc) => ({
                value: acc.id,
                label: resolveSidebarAccountTitle(acc, lang),
                sublabel: acc.email,
                icon: <ProviderIcon provider={acc.provider} size={18} />,
              }))}
            onChange={(val) =>
              workspace.updateSettings({ defaultSendAccountId: val })
            }
          />
        </div>

        <SwitchRow
          heading={t("settings.lockReplyAccountTitle")}
          desc={t("settings.lockReplyAccountDesc")}
          checked={s.lockReplyToOriginalAccount}
          onChange={(v) =>
            workspace.updateSettings({ lockReplyToOriginalAccount: v })
          }
        />

        <div className="settings-row">
          <div>
            <div style={{ fontSize: 13, fontWeight: 600 }}>
              {t("settings.undoWindowTitle")}
            </div>
            <div className="text-xs text-muted">
              {t("settings.undoWindowDesc")}
            </div>
          </div>
          <CustomSelect
            value={s.undoSendSeconds}
            ariaLabel={t("settings.undoWindowTitle")}
            options={[
              { value: 5, label: t("settings.sec5") },
              {
                value: 10,
                label: t("settings.sec10"),
                hint: t("settings.defaultHint"),
              },
              { value: 20, label: t("settings.sec20") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({
                undoSendSeconds: Number(val) as 5 | 10 | 20,
              })
            }
          />
        </div>
      </div>

      {activeAcc && (
        <ComposeSignatureCard
          key={`${activeAcc.id}:${activeAcc.signature}:${activeAcc.signatureHtml ?? ""}`}
          activeAcc={activeAcc}
        />
      )}
    </div>
  );
}
