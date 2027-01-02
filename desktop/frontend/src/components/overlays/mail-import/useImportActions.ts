import { useState } from "react";
import { useI18n } from "../../../i18n";
import {
  accountApi,
  mailImportApi,
  parseBackendError,
} from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";

export function useImportActions() {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const [creatingArchive, setCreatingArchive] = useState(false);
  const createArchive = async (name: string, email: string) => {
    setCreatingArchive(true);
    try {
      const created = await accountApi.createLocalArchiveAccount({
        name: name.trim(),
        email: email.trim(),
      });
      await workspace.refreshAccountsOnly();
      toastStore.pushToast({
        tone: "success",
        title: t("mailImport.localArchiveCreatedToast", { name: created.name }),
      });
      return created.id;
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
      return "";
    } finally {
      setCreatingArchive(false);
    }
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

  return {
    creatingArchive,
    createArchive,
    exportFailures: handleExportFailures,
  };
}
