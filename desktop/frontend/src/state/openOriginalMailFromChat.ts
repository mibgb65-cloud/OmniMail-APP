import { mailApi } from "../services/backendClient";
import type { ChatViewMode } from "../types/chat";
import type { FolderId } from "../types/mail";
import { notificationFolder } from "./notificationMailAnchor";
import { isWailsDesktop } from "./storageHelpers";
import type { useMailStore } from "./useMailStore";

export interface OpenOriginalMailTarget {
  id: string;
  folder?: string;
  accountId?: string;
}

export async function openOriginalMailFromChat(params: {
  signal?: AbortSignal;
  target: OpenOriginalMailTarget;
  mailStore: ReturnType<typeof useMailStore>;
  setViewMode: (mode: ChatViewMode) => void;
  setScreen?: (screen: "mail") => void;
  setCompactView?: (view: "reader" | "list") => void;
}): Promise<void> {
  const { target, mailStore, setViewMode, setScreen, setCompactView } = params;
  if (!target.id) return;

  if (isWailsDesktop()) {
    const detail = await mailApi.getThreadDetail(target.id).catch(() => null);
    if (params.signal?.aborted) return;
    if (detail && typeof mailStore.notificationActions?.show === "function") {
      // 桌面模式通过 notificationActions.show 锚定目标详情，避免跨目录或暂停态列表回退到首封邮件
      mailStore.notificationActions.show(detail);
      if (detail.unread) {
        void mailStore.markRead?.([detail.id], false);
      }
      setScreen?.("mail");
      setCompactView?.("reader");
      setViewMode("list");
      return;
    }
  }

  const demoMail = mailStore.mails?.find((m) => m.id === target.id);
  const resolvedFolder = notificationFolder(
    (demoMail?.folder ?? target.folder) as FolderId | undefined,
  );
  mailStore.selectFolder?.(resolvedFolder);
  const resolvedAccountId = demoMail?.accountId ?? target.accountId ?? null;
  if (
    mailStore.activeAccountId &&
    resolvedAccountId &&
    mailStore.activeAccountId !== resolvedAccountId
  ) {
    mailStore.setAccountFilter?.(resolvedAccountId);
  }
  mailStore.setFilterTab?.("all");
  mailStore.resetAdvSearch?.();
  mailStore.openMail(target.id);
  setScreen?.("mail");
  setCompactView?.("reader");
  setViewMode("list");
}
