import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  mailApi,
  parseBackendError,
  profileApi,
} from "../services/backendClient";
import type { ChatViewMode } from "../types/chat";
import type { MailItem } from "../types/mail";
import type { OverlayModal } from "../types/ui";
import type { NotificationMailIntent } from "./notificationMailIntent";

interface NavigationWorkspace {
  activeProfileId: string;
  activeProfile?: { locked?: boolean } | null;
  profiles: readonly { id: string; locked: boolean }[];
  overlay: OverlayModal;
  setOverlay: (overlay: OverlayModal) => void;
  setScreen: (screen: "mail") => void;
  setMailViewMode?: (mode: ChatViewMode) => void;
  setCompactView: (view: "reader" | "list") => void;
}

type Request = {
  target: NotificationMailIntent;
  askedFor?: string;
  awaitingProfile?: string;
};

export function useNotificationNavigation(
  workspace: NavigationWorkspace,
  reveal: (detail: MailItem | null) => void,
  markRead: (target: NotificationMailIntent) => Promise<unknown>,
) {
  const [ready, setReady] = useState(false);
  const [request, setRequest] = useState<NotificationMailIntent>();
  const [retry, setRetry] = useState(0);
  const [profileReadyId, setProfileReady] = useState("");
  const current = useRef<Request | undefined>(undefined);
  const running = useRef(false);
  const latest = useRef({ workspace, reveal, markRead });
  useLayoutEffect(() => {
    latest.current = { workspace, reveal, markRead };
  }, [workspace, reveal, markRead]);

  const open = useCallback(
    (target: NotificationMailIntent, fromBootstrap = false) => {
      if (fromBootstrap && current.current) return; // 较晚收到的实时点击优先于冷启动快照。
      const intent = { ...target };
      current.current = { target: intent };
      setRequest(intent);
    },
    [],
  );

  const { activeProfileId, activeProfile, overlay, profiles } = workspace;
  useEffect(() => {
    const nav = current.current;
    if (!ready || !request || nav?.target !== request || running.current)
      return;
    if (overlay.type === "profile-manage" && overlay.mode === "unlock") {
      const id = overlay.targetProfileId ?? activeProfileId;
      if (id === activeProfileId || id === request.profileId)
        nav.awaitingProfile = id;
      return;
    }
    const target = request;
    const targetProfile = profiles.find(
      (profile) => profile.id === target.profileId,
    );
    const isCurrent = target.profileId === activeProfileId;
    if (nav.awaitingProfile) {
      if (
        profileReadyId !== nav.awaitingProfile ||
        activeProfileId !== nav.awaitingProfile
      )
        return;
      nav.awaitingProfile = undefined;
    }

    const promptUnlock = (profileId: string) => {
      if (nav.askedFor === profileId) return;
      nav.askedFor = profileId;
      nav.awaitingProfile = profileId;
      setProfileReady("");
      latest.current.workspace.setOverlay({
        type: "profile-manage",
        mode: "unlock",
        targetProfileId: profileId,
      });
    };
    if (activeProfile?.locked) {
      promptUnlock(activeProfileId);
      return;
    }
    if (targetProfile?.locked) {
      promptUnlock(target.profileId);
      return;
    }

    const finish = (detail: MailItem | null) => {
      const w = latest.current.workspace;
      if (
        current.current !== nav ||
        w.activeProfile?.locked ||
        isUnlockOverlay(w.overlay)
      )
        return;
      current.current = undefined;
      setRequest(undefined);
      w.setScreen("mail");
      w.setMailViewMode?.("list");
      w.setOverlay({ type: "none" });
      w.setCompactView(detail ? "reader" : "list");
      latest.current.reveal(detail);
      if (detail?.unread) void latest.current.markRead(target);
    };

    if (!targetProfile) {
      finish(null);
      return;
    }
    running.current = true;
    const work = async () => {
      if (!isCurrent) {
        nav.awaitingProfile = target.profileId;
        setProfileReady("");
        await profileApi.switchProfile(target.profileId);
        // 只在 ProfileSwitched 的状态重置和数据重载完成后继续，避免跳转被迟到的事件清掉。
        return;
      }
      const detail = await mailApi.getThreadDetail(target.mailId, target);
      if (latest.current.workspace.activeProfileId !== target.profileId) {
        if (current.current === nav) {
          current.current = undefined;
          setRequest(undefined);
        }
        return;
      }
      finish(
        detail?.id === target.mailId && detail.accountId === target.accountId
          ? detail
          : null,
      );
    };
    void work()
      .catch((err: unknown) => {
        if (current.current !== nav) return;
        nav.awaitingProfile = undefined;
        if (parseBackendError(err).code === "ERR_PIN_REQUIRED")
          promptUnlock(target.profileId);
        else finish(null);
      })
      .finally(() => {
        running.current = false;
        if (current.current && (current.current !== nav || !isCurrent))
          setRetry((n) => n + 1);
      });
  }, [
    ready,
    request,
    retry,
    profileReadyId,
    activeProfileId,
    activeProfile?.locked,
    overlay,
    profiles,
  ]);

  return { open, setReady, setProfileReady };
}

function isUnlockOverlay(overlay: OverlayModal) {
  return overlay.type === "profile-manage" && overlay.mode === "unlock";
}
