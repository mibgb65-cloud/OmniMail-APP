import { useLayoutEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { isCloudId } from "../../../state/cloudFolders";
import { ModalShell } from "../../common/ModalShell";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { ClientSources } from "./clients/ClientSources";
import { useClientImport } from "./clients/useClientImport";
import { MailImportFooter } from "./MailImportFooter";
import { MailImportProgressSection } from "./MailImportProgressSection";
import { SyncImports } from "./sync/SyncImports";
import { useFileImport } from "./useFileImport";

export function MailImportModal(props: { initialAccountId?: string }) {
  const { workspace } = useApp();
  return <ImportDialog key={workspace.activeProfileId} {...props} />;
}

function ImportDialog({ initialAccountId }: { initialAccountId?: string }) {
  const { workspace, mailImportStore } = useApp();
  const { t } = useI18n();
  const [fromClient, setFromClient] = useState(true);
  const { job, isActive, watchReport } = mailImportStore;
  useLayoutEffect(() => watchReport?.(), [watchReport]);
  const showProgress = job.status !== "idle";
  const folderSync = job.syncOnly && isCloudId(job.targetFolder ?? "");
  const plan = useClientImport(fromClient && !showProgress, initialAccountId);
  const file = useFileImport(initialAccountId);
  const targetCount = new Set(
    plan.selected.map((row) => row.accountId).filter(Boolean),
  ).size;
  const close = () => workspace.setOverlay({ type: "none" });
  const current = fromClient ? plan : file;
  return (
    <ModalShell
      cardClassName="modal-flat-sections client-modal"
      heading={t(
        !showProgress
          ? "mailImport.modalHeading"
          : job.syncOnly
            ? isActive
              ? "mailImport.syncProgress"
              : "mailImport.syncResult"
            : isActive
              ? "mailImport.progressTitle"
              : "mailImport.resultTitle",
      )}
      maxWidth={folderSync ? 510 : 700}
      onClose={close}
      footer={
        <MailImportFooter
          uploadPst={!fromClient && file.uploadPst}
          destinations={fromClient ? targetCount : undefined}
          showProgress={showProgress}
          active={isActive}
          syncOnly={job.syncOnly}
          canStart={current.canStart}
          onStart={() => void current.start()}
          onBackground={close}
          onStop={() => void mailImportStore.cancelImport()}
          onNewImport={
            folderSync
              ? undefined
              : () => {
                  file.clear();
                  void mailImportStore.resetJob();
                }
          }
          onDone={() => {
            void mailImportStore.resetJob();
            close();
          }}
        />
      }
    >
      {showProgress ? (
        <MailImportProgressSection
          job={job}
          onExportFailures={() => void plan.exportFailures()}
        />
      ) : (
        <>
          <div
            className="segmented client-tabs"
            role="group"
            aria-label={t("mailImport.sourceSectionTitle")}
          >
            <Button
              variant="plain"
              aria-pressed={fromClient}
              disabled={file.busy}
              onClick={() => setFromClient(true)}
            >
              <Icon name="mail" size={15} />
              {t("mailImport.clientsTab")}
            </Button>
            <Button
              variant="plain"
              aria-pressed={!fromClient}
              disabled={plan.starting || plan.creatingArchive}
              onClick={() => setFromClient(false)}
            >
              <Icon name="file" size={15} />
              {t("mailImport.filesTab")}
            </Button>
          </div>
          {fromClient ? (
            <>
              <p className="client-description">{t("mailImport.intro")}</p>
              <ClientSources plan={plan} />
              <SyncImports initialAccountId={initialAccountId} />
            </>
          ) : (
            <>
              <p className="client-description">
                {t("mailImport.modalSubtitle")}
              </p>
              {file.body}
            </>
          )}
        </>
      )}
    </ModalShell>
  );
}
