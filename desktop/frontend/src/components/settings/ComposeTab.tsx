import { SettingsChoice } from "./SettingsChoice";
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
import { SignatureEditor } from "./SignatureEditor";
import { SettingDescription } from "./SettingDescription";
import { SwitchRow } from "./SwitchRow";

function ComposeSignatureCard({ activeAcc }: { activeAcc: EmailAccount }) {
  const { workspace, toastStore } = useApp();
  const { lang, t } = useI18n();
  const [draftSig, setDraftSig] = useState(activeAcc.signature);
  const [imageBusy, setImageBusy] = useState(false);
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
    <div className="settings-card compose-signature-card">
      <h3 className="settings-section-title">
        {t("settings.defaultAccountSignatureHeading", {
          tag: resolveSidebarAccountTitle(activeAcc, lang),
        })}
      </h3>
      <SwitchRow
        checked={workspace.settings.autoAppendSignature}
        heading={t("settings.autoAppendSignatureAria")}
        onChange={(v) => workspace.updateSettings({ autoAppendSignature: v })}
      />
      <SignatureEditor
        editorKey={`compose-tab-${activeAcc.id}`}
        signature={draftSig}
        signatureHtml={draftSigHtml}
        imageBusy={imageBusy}
        onImageBusyChange={setImageBusy}
        ariaLabel={t("settings.defaultSignatureAria")}
        onChange={({ signature, signatureHtml }) => {
          setDraftSig(signature);
          setDraftSigHtml(signatureHtml);
          if (saveStatus !== "idle") setSaveStatus("idle");
        }}
      />
      <div className="settings-actions settings-save-bar">
        <AsyncActionButton
          size="sm"
          status={imageBusy ? "idle" : saveStatus}
          disabled={imageBusy}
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
  const { settings: s, updateSettings } = workspace;
  const activeAcc =
    workspace.accounts.find((a) => a.id === s.defaultSendAccountId) ??
    workspace.accounts[0];

  return (
    <>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.composeHeading")}
        </h3>
        <SettingsChoice
          title={t("settings.composeDisplayMode")}
          value={s.composeDisplayMode ?? "pane"}
          choices={[
            { value: "pane", label: t("settings.composeDisplayPane") },
            { value: "popup", label: t("settings.composeDisplayPopup") },
          ]}
          onChange={(mode) => updateSettings({ composeDisplayMode: mode })}
        />
      </div>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.composeSafetyHeading")}
        </h3>
        <div className="settings-row">
          <SettingDescription heading={t("settings.defaultSendAccountTitle")} />
          <CustomSelect
            showSublabelInTrigger
            value={s.defaultSendAccountId}
            ariaLabel={t("settings.defaultSendAccountTitle")}
            minMenuWidth={280}
            options={workspace.accounts
              .filter((acc) => acc.sendMode !== "receive-only")
              .map((acc) => ({
                value: acc.id,
                label: resolveSidebarAccountTitle(acc, lang),
                sublabel: acc.email,
              }))}
            onChange={(val) => updateSettings({ defaultSendAccountId: val })}
          />
        </div>

        <SwitchRow
          heading={t("settings.lockReplyAccountTitle")}
          checked={s.lockReplyToOriginalAccount}
          onChange={(v) => updateSettings({ lockReplyToOriginalAccount: v })}
        />

        <div className="settings-row">
          <SettingDescription heading={t("settings.undoWindowTitle")} />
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
              updateSettings({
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
    </>
  );
}
