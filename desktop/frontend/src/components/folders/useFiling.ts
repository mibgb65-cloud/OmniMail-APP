import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/errorParser";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { isCloudId, type CloudFolder } from "../../state/cloudFolders";
import type { FolderId } from "../../types/mail";

export function useFiling() {
  const { workspace, mailStore, toastStore } = useApp();
  const { t } = useI18n();
  const chat = useOptionalChatView();
  function openFolder(f: CloudFolder) {
    chat?.setViewMode("list");
    workspace.setScreen("mail");
    workspace.setCompactView("list");
    mailStore.setAccountFilter(f.accountId);
    mailStore.selectFolder(f.id);
    mailStore.setFilterTab("all");
    mailStore.resetAdvSearch();
  }
  async function move(
    ids: string[],
    target: FolderId,
    name: string,
    account?: string,
  ) {
    if (isCloudId(target)) {
      const selected = new Set(ids);
      const valid = mailStore.mails.filter(
        (m) => selected.has(m.id) && m.accountId === account,
      );
      if (valid.length !== ids.length || !account) {
        toastStore.pushToast({
          tone: "danger",
          title: t("folders.moveFailed"),
          detail: t("folders.mixed"),
        });
        return false;
      }
      if (valid.every((m) => m.folder === target)) return true;
    }
    try {
      await mailStore.moveToFolder(ids, target);
      if (isCloudId(target) || isCloudId(mailStore.activeFolder))
        workspace.reloadFolders();
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.movedMailsToFolder", {
          folder: name,
          count: ids.length,
        }),
      });
      return true;
    } catch (e) {
      toastStore.pushToast({
        tone: "danger",
        title: t("folders.moveFailed"),
        detail: parseBackendError(e).message,
      });
      return false;
    }
  }
  return { openFolder, move };
}
