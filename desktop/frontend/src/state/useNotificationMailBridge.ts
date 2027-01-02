import { useLayoutEffect, useRef } from "react";
import { mailApi } from "../services/backendClient";
import type { ChatViewMode } from "../types/chat";
import type { NotificationMailIntent } from "./notificationMailIntent";
import { useFiledMailNotice } from "./useFiledMailNotice";
import type { useToasts } from "./useToasts";
import { useNotificationNavigation } from "./useNotificationNavigation";
import type { useMailStore } from "./useMailStore";
import type { useWorkspaceStore } from "./useWorkspaceStore";

export function useNotificationRead(
  workspace: ReturnType<typeof useWorkspaceStore>,
  mail: ReturnType<typeof useMailStore>["notificationActions"],
) {
  const latest = useRef({ workspace, mail });
  useLayoutEffect(() => {
    latest.current = { workspace, mail };
  }, [workspace, mail]);
  return async (target: NotificationMailIntent) => {
    try {
      await mailApi.markNotificationRead(target);
      const w = latest.current.workspace;
      if (
        w.activeProfileId === target.profileId &&
        !w.activeProfile?.locked &&
        !(w.overlay.type === "profile-manage" && w.overlay.mode === "unlock")
      )
        latest.current.mail.read(target.mailId);
    } catch {
      // 已跳转，但邮件可能刚被删除或空间已关闭。不要重试更新其他空间。
    }
  };
}

export function useNotificationMailBridge(
  workspace: ReturnType<typeof useWorkspaceStore>,
  mail: ReturnType<typeof useMailStore>["notificationActions"],
  toasts: ReturnType<typeof useToasts>,
  setMailViewMode?: (mode: ChatViewMode) => void,
) {
  const markRead = useNotificationRead(workspace, mail);
  const navigation = useNotificationNavigation(
    { ...workspace, setMailViewMode },
    mail.show,
    markRead,
  );
  const locked =
    workspace.activeProfile?.locked ||
    (workspace.overlay.type === "profile-manage" &&
      workspace.overlay.mode === "unlock");
  useFiledMailNotice(
    locked ? "" : workspace.activeProfileId,
    toasts,
    navigation.open,
  );
  return {
    onOpenNotification: navigation.open,
    onNotificationReady: navigation.setReady,
    onNotificationProfileReady: navigation.setProfileReady,
  };
}
