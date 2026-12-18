import { SettingsGroup } from "./SettingsGroup";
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
import { ToggleSwitch } from "../common/ModalShell";
import { ProviderIcon } from "../common/ProviderIcon";
import { SignatureEditor } from "./SignatureEditor";
import { SettingDescription } from "./SettingDescription";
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
    <div className="settings-card compose-signature-card">
      <div className="settings-row">
        <strong className="settings-section-title">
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
      <div className="settings-actions settings-save-bar">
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
  const { settings: s, updateSettings } = workspace;
  const activeAcc =
    workspace.accounts.find((a) => a.id === s.defaultSendAccountId) ??
    workspace.accounts[0];

  return (
    <>
      <div className="settings-card">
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
        <strong className="settings-section-title">
          {t("settings.composeSafetyHeading")}
        </strong>
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.defaultSendAccountTitle")}
            desc={t("settings.defaultSendAccountDesc")}
          />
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
                icon: <ProviderIcon provider={acc.provider} size={18} />,
              }))}
            onChange={(val) => updateSettings({ defaultSendAccountId: val })}
          />
        </div>

        <SwitchRow
          heading={t("settings.lockReplyAccountTitle")}
          desc={t("settings.lockReplyAccountDesc")}
          checked={s.lockReplyToOriginalAccount}
          onChange={(v) => updateSettings({ lockReplyToOriginalAccount: v })}
        />

        <div className="settings-row">
          <SettingDescription
            heading={t("settings.undoWindowTitle")}
            desc={t("settings.undoWindowDesc")}
          />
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
        <SettingsGroup
          title={t("settings.signatureGroup")}
          icon="pencil"
          summary={resolveSidebarAccountTitle(activeAcc, lang)}
        >
          <ComposeSignatureCard
            key={`${activeAcc.id}:${activeAcc.signature}:${activeAcc.signatureHtml ?? ""}`}
            activeAcc={activeAcc}
          />
        </SettingsGroup>
      )}
    </>
  );
}
