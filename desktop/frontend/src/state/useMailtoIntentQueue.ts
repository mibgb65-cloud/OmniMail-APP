import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { t } from "../i18n";
import type { EmailAccount } from "../types/account";
import type { OverlayModal, WorkspaceScreen } from "../types/ui";
import type {
  ComposePrefillInput,
  OpenPrefilledResult,
} from "./composeDraftHelpers";

const NO_ACCOUNT_INTENT_TTL_MS = 15 * 60 * 1000;

interface PendingComposeRequest {
  prefill: ComposePrefillInput;
  createdAt: number;
  promptedUnlock?: boolean;
  promptedNoAccount?: boolean;
}

export interface MailtoIntentQueueDeps {
  ready: boolean;
  hydrating: boolean;
  screen: WorkspaceScreen;
  setScreen: (screen: WorkspaceScreen) => void;
  activeProfileId: string;
  activeProfileLocked: boolean;
  accounts: EmailAccount[];
  overlay: OverlayModal;
  setOverlay: (overlay: OverlayModal) => void;
  openPrefilledCompose: (
    input?: ComposePrefillInput,
  ) => Promise<OpenPrefilledResult>;
  pushToast: (notice: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
}

export function useMailtoIntentQueue(deps: MailtoIntentQueueDeps) {
  const {
    ready,
    hydrating,
    screen,
    activeProfileId,
    activeProfileLocked,
    accounts,
    overlay,
    setOverlay,
    pushToast,
  } = deps;
  const accountCount = accounts.length;
  const [tick, setTick] = useState(0);
  const pendingRef = useRef<PendingComposeRequest | null>(null);
  const runningRef = useRef(false);
  const latestRef = useRef(deps);

  useLayoutEffect(() => {
    latestRef.current = deps;
  });

  const enqueue = useCallback((prefill?: ComposePrefillInput) => {
    pendingRef.current = {
      prefill: prefill ? { ...prefill } : {},
      createdAt: Date.now(),
    };
    setTick((n) => n + 1);
  }, []);

  useEffect(() => {
    const req = pendingRef.current;
    if (!req || !ready || hydrating || runningRef.current) return;
    if (screen === "onboarding") return;

    if (
      req.promptedNoAccount &&
      Date.now() - req.createdAt > NO_ACCOUNT_INTENT_TTL_MS
    ) {
      pendingRef.current = null;
      return;
    }

    if (activeProfileLocked) {
      if (
        !req.promptedUnlock &&
        !(overlay.type === "profile-manage" && overlay.mode === "unlock")
      ) {
        req.promptedUnlock = true;
        setOverlay({
          type: "profile-manage",
          mode: "unlock",
          targetProfileId: activeProfileId,
        });
      }
      return;
    }

    if (overlay.type === "profile-manage") return;

    if (accountCount === 0) {
      if (!req.promptedNoAccount) {
        req.promptedNoAccount = true;
        pushToast({
          tone: "warning",
          title: t("toasts.mailtoRequiresAccountTitle"),
          detail: t("toasts.mailtoRequiresAccountDetail"),
        });
        setOverlay({ type: "add-account" });
      }
      return;
    }

    runningRef.current = true;
    void latestRef.current
      .openPrefilledCompose(req.prefill)
      .then((res) => {
        const cur = latestRef.current;
        if (pendingRef.current !== req) return;
        if (res.status === "pin-locked") {
          cur.setOverlay({
            type: "profile-manage",
            mode: "unlock",
            targetProfileId: cur.activeProfileId,
          });
          return;
        }
        if (res.status === "no-account") {
          if (!req.promptedNoAccount) {
            req.promptedNoAccount = true;
            cur.pushToast({
              tone: "warning",
              title: t("toasts.mailtoRequiresAccountTitle"),
              detail: t("toasts.mailtoRequiresAccountDetail"),
            });
            cur.setOverlay({ type: "add-account" });
          }
          return;
        }
        pendingRef.current = null;
        if (res.status === "error") {
          if (res.message)
            cur.pushToast({ tone: "danger", title: res.message });
          return;
        }
        if (cur.screen === "muse" || cur.screen === "workbuddy") {
          cur.setScreen("mail");
        }
        if (cur.overlay.type !== "none") cur.setOverlay({ type: "none" });
        if (res.replacedExisting) {
          cur.pushToast({
            tone: "info",
            title: t("toasts.previousDraftSavedToFolder"),
          });
        }
      })
      .finally(() => {
        runningRef.current = false;
        if (pendingRef.current && pendingRef.current !== req) {
          setTick((n) => n + 1);
        }
      });
  }, [
    tick,
    ready,
    hydrating,
    screen,
    activeProfileId,
    activeProfileLocked,
    accountCount,
    overlay,
    setOverlay,
    pushToast,
  ]);

  return { enqueue };
}
