import { useLayoutEffect } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { ClientSources } from "../../overlays/mail-import/clients/ClientSources";
import {
  ClientMark,
  useClientLabel,
} from "../../overlays/mail-import/clients/ClientMark";
import { useClientImport } from "../../overlays/mail-import/clients/useClientImport";
import { MailImportProgressSection } from "../../overlays/mail-import/MailImportProgressSection";
import { Button } from "../../ui/button";
import { SetupIntro, SetupPanel } from "./SetupLayout";

export function ImportStep({
  onBack,
  onNext,
}: {
  onBack: () => void;
  onNext: () => void;
}) {
  const { mailImportStore } = useApp();
  const { job, isActive, watchReport } = mailImportStore;
  useLayoutEffect(() => watchReport?.(), [watchReport]);
  const { t } = useI18n();
  const label = useClientLabel();
  const idle = job.status === "idle";
  const plan = useClientImport(idle);
  const hasSources = plan.rows.length > 0;
  const busy = plan.starting || plan.creatingArchive;
  const next = () => {
    if (!idle && !isActive) void mailImportStore.resetJob();
    onNext();
  };
  return (
    <>
      <SetupIntro
        title={t("onboarding.importTitle")}
        description={t("mailImport.intro")}
        showConnections
      >
        <ul className="client-examples">
          {[
            "Outlook",
            "Thunderbird",
            "Apple Mail",
            "Foxmail",
            "NetEase MailMaster",
            "Windows Live Mail",
          ].map((client) => (
            <li key={client}>
              <ClientMark client={client} />
              <span>{label(client)}</span>
            </li>
          ))}
        </ul>
        <p className="client-note">
          <Icon name="clock" size={15} />
          {t(
            isActive
              ? job.syncOnly
                ? "onboarding.continueSync"
                : "onboarding.continueImport"
              : idle
                ? "onboarding.importLater"
                : "onboarding.syncLater",
          )}
        </p>
      </SetupIntro>
      <SetupPanel
        step={3}
        title={t(
          idle
            ? "mailImport.sourceSectionTitle"
            : job.syncOnly
              ? isActive
                ? "mailImport.syncProgress"
                : "mailImport.syncResult"
              : isActive
                ? "mailImport.progressTitle"
                : "mailImport.resultTitle",
        )}
        onBack={isActive ? undefined : onBack}
        busy={busy}
        secondary={
          idle ? (
            hasSources && (
              <Button variant="ghost" disabled={busy} onClick={onNext}>
                {t("onboarding.skipImport")}
              </Button>
            )
          ) : isActive ? (
            <Button
              variant="ghost"
              onClick={() => void mailImportStore.cancelImport()}
            >
              {t(job.syncOnly ? "mailImport.syncStop" : "mailImport.stopBtn")}
            </Button>
          ) : (
            <Button
              variant="ghost"
              onClick={() => void mailImportStore.resetJob()}
            >
              {t("mailImport.newImportBtn")}
            </Button>
          )
        }
        action={
          idle && hasSources ? (
            <Button
              key="start"
              disabled={!plan.canStart}
              onClick={() => void plan.start()}
            >
              <Icon name="download" size={15} />
              {t("mailImport.startBtn")}
            </Button>
          ) : (
            <Button key="next" onClick={next} disabled={busy}>
              {t(idle ? "onboarding.skipImport" : "onboarding.nextStep")}
              <Icon name="arrowRight" size={15} />
            </Button>
          )
        }
      >
        {idle ? (
          <ClientSources plan={plan} />
        ) : (
          <MailImportProgressSection
            job={job}
            onExportFailures={() => void plan.exportFailures()}
          />
        )}
      </SetupPanel>
    </>
  );
}
