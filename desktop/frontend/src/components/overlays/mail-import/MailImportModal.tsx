import { useState } from "react";
import { useI18n } from "../../../i18n";
import {
  accountApi,
  mailImportApi,
  parseBackendError,
} from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import {
  isMailImportActive,
  type MailImportScanSummary,
} from "../../../types/mailImport";
import { ModalShell } from "../../common/ModalShell";
import { MailImportFooter } from "./MailImportFooter";
import { MailImportProgressSection } from "./MailImportProgressSection";
import { MailImportSourceSection } from "./MailImportSourceSection";
import { MailImportTargetSection } from "./MailImportTargetSection";

export function MailImportModal({
  initialAccountId,
}: {
  initialAccountId?: string;
}) {
  const { workspace, mailImportStore, toastStore } = useApp();
  const { t } = useI18n();
  const [summary, setSummary] = useState<MailImportScanSummary | null>(null);
  const [scanning, setScanning] = useState(false);
  const [creatingArchive, setCreatingArchive] = useState(false);
  const [accountId, setAccountId] = useState(
    () => initialAccountId || workspace.accounts[0]?.id || "",
  );
  const [upload, setUpload] = useState(false);
  const destination = workspace.accounts.find((a) => a.id === accountId);
  const uploadPst = Boolean(
    upload && summary?.pstCount && destination?.protocol === "imap",
  );
  const [folder, setFolder] = useState("archive");
  const [markAsRead, setMarkAsRead] = useState(true);
  const [skipDuplicates, setSkipDuplicates] = useState(true);
  const [mapSubdirsToLabels, setMapSubdirsToLabels] = useState(true);
  const [tagLabelName, setTagLabelName] = useState("");
  const { job } = mailImportStore;
  const active = isMailImportActive(job.status);
  const showProgress = job.status !== "idle";
  const closeModal = () => workspace.setOverlay({ type: "none" });
  const pickSource = async (mode: "files" | "directory") => {
    setScanning(true);
    try {
      const res =
        mode === "directory"
          ? await mailImportApi.pickDirectory()
          : await mailImportApi.pickFiles();
      if (res.rootPaths.length > 0) {
        setSummary(res);
        setUpload(false);
        setMarkAsRead(!res.pstCount);
      }
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    } finally {
      setScanning(false);
    }
  };
  const handleCreateLocalArchive = async (name: string, email: string) => {
    setCreatingArchive(true);
    try {
      const created = await accountApi.createLocalArchiveAccount({
        name: name.trim(),
        email: email.trim(),
      });
      await workspace.refreshAccountsOnly();
      setUpload(false);
      setAccountId(created.id);
      toastStore.pushToast({
        tone: "success",
        title: t("mailImport.localArchiveCreatedToast", { name: created.name }),
      });
      return true;
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
      return false;
    } finally {
      setCreatingArchive(false);
    }
  };
  const handleStart = async () => {
    if (!summary || !canStart) return;
    await mailImportStore.startImport({
      accountId,
      targetFolder: folder,
      paths: summary.rootPaths,
      markAsRead,
      uploadPst,
      skipDuplicates: uploadPst || skipDuplicates,
      mapSubdirsToLabels,
      tagLabelName: tagLabelName.trim(),
    });
  };
  const handleExportFailures = async () => {
    try {
      const saved = await mailImportApi.exportFailures();
      if (saved) {
        toastStore.pushToast({
          tone: "success",
          title: t("mailImport.exportFailuresSuccess"),
          detail: saved,
        });
      }
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    }
  };
  const canStart = Boolean(
    !scanning &&
    summary &&
    summary.totalFiles > 0 &&
    destination &&
    !creatingArchive,
  );

  return (
    <ModalShell
      cardClassName="modal-flat-sections"
      heading={t("mailImport.modalHeading")}
      subtitle={t("mailImport.modalSubtitle")}
      maxWidth={620}
      onClose={closeModal}
      footer={
        <MailImportFooter
          uploadPst={uploadPst}
          showProgress={showProgress}
          active={active}
          canStart={canStart}
          onStart={() => void handleStart()}
          onBackground={closeModal}
          onStop={() => void mailImportStore.cancelImport()}
          onNewImport={() => {
            setSummary(null);
            void mailImportStore.resetJob();
          }}
          onDone={() => {
            void mailImportStore.resetJob();
            closeModal();
          }}
        />
      }
    >
      {showProgress ? (
        <MailImportProgressSection
          job={job}
          onExportFailures={() => void handleExportFailures()}
        />
      ) : (
        <>
          <MailImportSourceSection
            summary={summary}
            scanning={scanning}
            onPickFiles={() => void pickSource("files")}
            onPickDirectory={() => void pickSource("directory")}
            onClear={() => setSummary(null)}
          />
          <MailImportTargetSection
            accounts={workspace.accounts}
            accountId={accountId}
            folder={folder}
            markAsRead={markAsRead}
            skipDuplicates={skipDuplicates}
            mapSubdirsToLabels={mapSubdirsToLabels}
            tagLabelName={tagLabelName}
            creatingArchive={creatingArchive}
            onAccountChange={(id) => {
              setUpload(false);
              setAccountId(id);
            }}
            summary={summary}
            uploadPst={uploadPst}
            onUpload={setUpload}
            onFolderChange={setFolder}
            onMarkAsReadChange={setMarkAsRead}
            onSkipDuplicatesChange={setSkipDuplicates}
            onMapSubdirsChange={setMapSubdirsToLabels}
            onTagLabelChange={setTagLabelName}
            onCreateLocalArchive={handleCreateLocalArchive}
          />
        </>
      )}
    </ModalShell>
  );
}
