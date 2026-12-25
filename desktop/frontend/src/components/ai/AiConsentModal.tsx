import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { profileApi } from "../../services/backendClient";
import type { MailAiAction } from "../../types/mailAi";
import { AiConsentScope } from "./AiConsentScope";
import { Checkbox } from "../common/Checkbox";
import { ModalShell } from "../common/ModalShell";

export function AiConsentModal({
  actionLabel,
  action,
  mailId,
  profileId,
}: {
  actionLabel: string;
  action: MailAiAction;
  mailId: string;
  profileId: string;
}) {
  const { t } = useI18n();
  const { workspace, mailStore, aiStore, toastStore } = useApp();
  const [rememberChoice, setRememberChoice] = useState(false);
  const mail = mailStore.selectedMail;
  const canConfirm =
    mail?.id === mailId &&
    workspace.activeProfileId === profileId &&
    workspace.screen === "mail" &&
    workspace.settings.aiEnabled &&
    aiStore.result.status !== "processing" &&
    !aiStore.isSensitiveBlocked(mail);

  const handleConfirm = () => {
    if (!mail || !canConfirm) return;
    workspace.setOverlay({ type: "none" });
    aiStore.runAction(mailId, action, true);
    if (rememberChoice) {
      const patch = { aiRequireConfirmEachTime: false };
      void profileApi
        .updateAppSettings(profileId, patch)
        .then(() => workspace.applySettingsFromBackend(patch, profileId))
        .catch(() =>
          toastStore.pushToast({
            tone: "warning",
            title: t("toasts.consentSavePrefFailed"),
          }),
        );
    }
  };

  return (
    <ModalShell
      heading={t("ai.consentHeading")}
      subtitle={t("ai.consentSubtitle", { action: actionLabel })}
      maxWidth={520}
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <Button
            variant="ghost"
            onClick={() =>
              workspace.setOverlay({
                type: "settings",
                tab: "ai",
                aiSection: "sharing",
              })
            }
          >
            {t("ai.consentGoSettings")}
          </Button>
          <div className="row">
            <Button
              variant="secondary"
              onClick={() => workspace.setOverlay({ type: "none" })}
            >
              {t("common.cancel")}
            </Button>
            <Button disabled={!canConfirm} onClick={handleConfirm}>
              {t("ai.consentConfirmBtn")}
            </Button>
          </div>
        </>
      }
    >
      <AiConsentScope
        action={action.kind}
        direction={action.kind === "draft" ? action.direction : undefined}
      />

      <Checkbox
        checked={rememberChoice}
        onChange={setRememberChoice}
        ariaLabel={t("ai.consentRememberAria")}
      >
        {t("ai.consentRememberLabel")}
      </Checkbox>
    </ModalShell>
  );
}
