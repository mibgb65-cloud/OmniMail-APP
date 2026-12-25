import { useEffect, useState } from "react";
import { findProviderCatalogItem } from "../../../data/providers";
import { useI18n, localizeProviderPreset } from "../../../i18n";
import { validProxyDraft } from "../../../services/accountProxyApi";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { Button } from "../../ui/button";
import { resolveProviderTargetOverlay } from "../addAccountCatalog";
import { ManualImapInputs, type ManualController } from "../ManualImapInputs";
import { SetupIntro, SetupPanel } from "./SetupLayout";

const popular = [
  "gmail",
  "outlook",
  "qq",
  "netease",
  "icloud",
  "mail263",
] as const;

interface MailStepProps {
  manual: ManualController;
  onBack: () => void;
  onNext: () => void;
}

export function MailStep({ manual, onBack, onNext }: MailStepProps) {
  const { workspace, connectStore } = useApp();
  const { lang, t } = useI18n();
  const tasks = connectStore.tasks;
  // 回到第二步时，已在同步的账号不能再次触发跳转。
  const [connectedBefore] = useState(
    () =>
      new Set(tasks.filter((task) => task.accountId).map((task) => task.id)),
  );
  const connected = tasks.some(
    (task) =>
      task.accountId &&
      !task.exiting &&
      !connectedBefore.has(task.id) &&
      (task.phase === "syncing" ||
        task.phase === "done" ||
        task.phase === "sync-issue"),
  );
  const busy = tasks.some((task) => !task.exiting && task.phase === "testing");
  useEffect(() => {
    if (connected && workspace.overlay.type === "none") onNext();
  }, [connected, workspace.overlay.type, onNext]);
  const { form, proxy } = manual;
  const ready =
    validProxyDraft(proxy) &&
    form.email.includes("@") &&
    Boolean(form.imapHost.trim() && form.smtpHost.trim() && form.password);
  const count = workspace.accounts.length;
  return (
    <>
      <SetupIntro
        title={t("onboarding.mailStep")}
        description={t("onboarding.mailHelp")}
        showConnections
      >
        {count > 0 && (
          <div className="ob-connected">
            <Icon name="checkCircle" />
            {t("onboarding.mailConnected", { count })}
          </div>
        )}
        <div className="ob-choices">
          {popular.map((id) => {
            const item = localizeProviderPreset(
              findProviderCatalogItem(id),
              lang,
            );
            return (
              <Button
                variant="plain"
                key={id}
                disabled={busy}
                onClick={() =>
                  workspace.setOverlay(resolveProviderTargetOverlay(item))
                }
              >
                <ProviderIcon provider={id} size={22} />
                {item.name}
              </Button>
            );
          })}
        </div>
        <Button
          className="ob-more"
          variant="plain"
          disabled={busy}
          onClick={() => workspace.setOverlay({ type: "add-account" })}
        >
          {t("onboarding.allMail")}
          <Icon name="chevronRight" size={13} />
        </Button>
      </SetupIntro>
      <SetupPanel
        step={2}
        title={
          <>
            {t("onboarding.mailForm")}
            <small>IMAP / SMTP</small>
          </>
        }
        onBack={onBack}
        busy={busy}
        secondary={
          <Button variant="ghost" disabled={busy} onClick={onNext}>
            {t(count ? "onboarding.nextStep" : "onboarding.later")}
          </Button>
        }
        action={
          <Button disabled={busy || !ready} onClick={manual.handleSave}>
            {t(
              busy
                ? "common.handshakeRunningIdle"
                : "onboarding.manualTestSaveIdle",
            )}
          </Button>
        }
      >
        <div className="pcm-form-col" inert={busy}>
          <ManualImapInputs controller={manual} />
        </div>
      </SetupPanel>
    </>
  );
}
