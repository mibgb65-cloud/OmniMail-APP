import { useState } from "react";
import {
  mailImportApi,
  parseBackendError,
} from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { MailImportScanSummary } from "../../../types/mailImport";
import { MailImportSourceSection } from "./MailImportSourceSection";
import { MailImportTargetSection } from "./MailImportTargetSection";
import { useImportActions } from "./useImportActions";

export function useFileImport(initialAccountId?: string) {
  const { workspace, mailImportStore, toastStore } = useApp();
  const [summary, setSummary] = useState<MailImportScanSummary | null>(null);
  const [scanning, setScanning] = useState(false);
  const { creatingArchive, createArchive } = useImportActions();
  const [accountId, setAccountId] = useState(
    () => initialAccountId || workspace.accounts[0]?.id || "",
  );
  const [upload, setUpload] = useState(false);
  const destination = workspace.accounts.find((a) => a.id === accountId);
  const uploadPst = Boolean(
    upload && summary?.pstCount && destination?.protocol === "imap",
  );
  const [folder, setFolder] = useState("auto");
  const selectAccount = (id: string) => {
    setUpload(false);
    setAccountId(id);
    if (folder.startsWith("imap:")) setFolder("auto");
  };
  const [markAsRead, setMarkAsRead] = useState(true);
  const [skipDuplicates, setSkipDuplicates] = useState(true);
  const [mapSubdirsToLabels, setMapSubdirsToLabels] = useState(false);
  const [tagLabelName, setTagLabelName] = useState("");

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

  const handleStart = async () => {
    if (!summary || !canStart) return;
    await mailImportStore.startImport({
      accountId,
      targetFolder: folder === "auto" ? "inbox" : folder,
      keepFolders: folder === "auto",
      paths: summary.rootPaths,
      markAsRead,
      uploadPst,
      skipDuplicates: uploadPst || skipDuplicates,
      mapSubdirsToLabels,
      tagLabelName: tagLabelName.trim(),
    });
  };

  const canStart = Boolean(
    !scanning &&
    summary &&
    summary.totalFiles > 0 &&
    destination &&
    !creatingArchive,
  );

  return {
    canStart,
    uploadPst,
    start: handleStart,
    busy: scanning || creatingArchive,
    clear: () => {
      setSummary(null);
      setUpload(false);
    },
    body: (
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
          onAccountChange={selectAccount}
          summary={summary}
          uploadPst={uploadPst}
          onUpload={setUpload}
          onFolderChange={setFolder}
          onMarkAsReadChange={setMarkAsRead}
          onSkipDuplicatesChange={setSkipDuplicates}
          onMapSubdirsChange={setMapSubdirsToLabels}
          onTagLabelChange={setTagLabelName}
          onCreateLocalArchive={async (name, email) => {
            const id = await createArchive(name, email);
            if (!id) return false;
            selectAccount(id);
            return true;
          }}
        />
      </>
    ),
  };
}
