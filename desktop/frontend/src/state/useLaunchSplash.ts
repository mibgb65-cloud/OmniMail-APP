import { useEffect, useState } from "react";
import { CheckConnection } from "../../bindings/omnimail/desktopservice";
import { useI18n } from "../i18n";
import { resolveLaunchSplashOptions } from "./launchSplashOptions";
import { isWailsDesktop } from "./storageHelpers";

export type SplashPhase = "waiting" | "active" | "exiting" | "done";

export interface LaunchSplashParams {
  accountCount: number;
  workspaceReady?: boolean;
}

const MIN_HOLD_MS = 850;
const MAX_WAIT_MS = 4000;
const SLOW_THRESHOLD_MS = 2000;
const STAGE_THREE_MS = 3200;
const EXIT_MS = 260;
const REDUCED_EXIT_MS = 120;

const isHmrReload = Boolean(import.meta.hot?.data?.hmrReloaded);
if (import.meta.hot) {
  import.meta.hot.dispose((data) => {
    data.hmrReloaded = true;
  });
}

function waitMs(ms: number): Promise<void> {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

async function runMinSplashHold(extraHoldMs: number): Promise<void> {
  const tasks: Promise<unknown>[] = [waitMs(MIN_HOLD_MS + extraHoldMs)];
  if (isWailsDesktop()) {
    tasks.push(Promise.race([CheckConnection().catch(() => ""), waitMs(1200)]));
  }
  if (typeof document !== "undefined" && document.fonts?.ready) {
    tasks.push(
      Promise.race([document.fonts.ready.catch(() => null), waitMs(600)]),
    );
  }
  await Promise.all(tasks);
}

export function useLaunchSplash(input: number | LaunchSplashParams) {
  const accountCount = typeof input === "number" ? input : input.accountCount;
  const workspaceReady =
    typeof input === "number" ? true : (input.workspaceReady ?? true);
  const { t } = useI18n();
  const [boot] = useState(() => resolveLaunchSplashOptions(isHmrReload));
  const [visibleStarted, setVisibleStarted] = useState(false);
  const [minHoldDone, setMinHoldDone] = useState(false);
  const [forceRelease, setForceRelease] = useState(false);
  const [exitDone, setExitDone] = useState(() => boot.skip);
  const [progress, setProgress] = useState(0.22);
  const [isSlowLoad, setIsSlowLoad] = useState(false);
  const [stageIndex, setStageIndex] = useState<0 | 1 | 2>(0);

  const readyToReveal = minHoldDone && (workspaceReady || forceRelease);
  const phase: SplashPhase = exitDone
    ? "done"
    : !visibleStarted
      ? "waiting"
      : readyToReveal
        ? "exiting"
        : "active";

  useEffect(() => {
    if (phase === "done") {
      document.documentElement.removeAttribute("data-splash-active");
      return;
    }
    document.documentElement.setAttribute(
      "data-splash-active",
      phase === "exiting" ? "exiting" : "true",
    );
  }, [phase]);

  const waitingForWindow = phase === "waiting";
  useEffect(() => {
    if (!waitingForWindow) return;
    let frame = 0;
    const startWhenVisible = () => {
      window.cancelAnimationFrame(frame);
      if (document.visibilityState === "visible") {
        frame = window.requestAnimationFrame(() => {
          if (document.visibilityState === "visible") setVisibleStarted(true);
        });
      }
    };
    document.addEventListener("visibilitychange", startWhenVisible);
    startWhenVisible();
    return () => {
      document.removeEventListener("visibilitychange", startWhenVisible);
      window.cancelAnimationFrame(frame);
    };
  }, [waitingForWindow]);

  useEffect(() => {
    if (boot.skip || !visibleStarted || exitDone) return;
    let cancelled = false;
    const t1 = window.setTimeout(() => {
      if (!cancelled) setProgress(0.58);
    }, 240);
    const t2 = window.setTimeout(() => {
      if (!cancelled) setProgress(0.84);
    }, 540);
    const slowTimer = window.setTimeout(() => {
      if (!cancelled) {
        setIsSlowLoad(true);
        setStageIndex(1);
      }
    }, SLOW_THRESHOLD_MS);
    const stageThreeTimer = window.setTimeout(() => {
      if (!cancelled) setStageIndex(2);
    }, STAGE_THREE_MS);
    const maxWaitTimer = window.setTimeout(() => {
      if (!cancelled) setForceRelease(true);
    }, MAX_WAIT_MS + boot.extraHoldMs);

    void runMinSplashHold(boot.extraHoldMs).then(() => {
      if (!cancelled) setMinHoldDone(true);
    });

    return () => {
      cancelled = true;
      window.clearTimeout(t1);
      window.clearTimeout(t2);
      window.clearTimeout(slowTimer);
      window.clearTimeout(stageThreeTimer);
      window.clearTimeout(maxWaitTimer);
    };
  }, [boot.extraHoldMs, boot.skip, exitDone, visibleStarted]);

  const isExiting = phase === "exiting";
  useEffect(() => {
    if (!isExiting) return;
    const reduced =
      window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;
    const exitTimer = window.setTimeout(
      () => {
        window.__OMNIMAIL_SPLASH_STATE__ = "done";
        setExitDone(true);
      },
      reduced ? REDUCED_EXIT_MS : EXIT_MS,
    );
    return () => window.clearTimeout(exitTimer);
  }, [isExiting]);

  const firstStageText =
    accountCount > 0
      ? t("topbar.splashLoadingAccounts", { count: accountCount })
      : t("topbar.splashRestoringCache");
  const statusMessages: [string, string, string] = [
    firstStageText,
    t("topbar.splashRestoringCache"),
    t("topbar.splashCheckingKeyring"),
  ];

  const workspaceSplashState: "holding" | "revealing" | undefined =
    phase === "waiting" || phase === "active"
      ? "holding"
      : phase === "exiting"
        ? "revealing"
        : undefined;

  return {
    phase,
    progress: phase === "exiting" || phase === "done" ? 1 : progress,
    isSlowLoad,
    statusText: statusMessages[stageIndex],
    workspaceSplashState,
  };
}
