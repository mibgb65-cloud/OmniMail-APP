import { Window } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { detectClientPlatform } from "../utils/platform";
import { isWailsDesktop } from "./storageHelpers";

function detectDOMFullscreen(): boolean {
  if (typeof window === "undefined" || typeof document === "undefined") {
    return false;
  }
  if (document.fullscreenElement) return true;
  const screenH = window.screen?.height ?? 0;
  const screenW = window.screen?.width ?? 0;
  return (
    screenH > 0 &&
    screenW > 0 &&
    Math.abs(window.innerHeight - screenH) <= 2 &&
    Math.abs(window.innerWidth - screenW) <= 2
  );
}

export function usePlatformDomSync(buildPlatform?: string) {
  const resolved = detectClientPlatform(buildPlatform);
  const isMac = resolved === "darwin";
  const dataPlatform = isMac
    ? "darwin"
    : resolved === "linux"
      ? "linux"
      : "windows";
  const [rawFullscreen, setRawFullscreen] =
    useState<boolean>(detectDOMFullscreen);
  const isFullscreen = isMac && rawFullscreen;

  useEffect(() => {
    if (typeof document === "undefined") return;
    document.documentElement.setAttribute("data-platform", dataPlatform);
  }, [dataPlatform]);

  useEffect(() => {
    if (!isMac || typeof window === "undefined") {
      if (typeof document !== "undefined") {
        document.documentElement.removeAttribute("data-fullscreen");
      }
      return;
    }

    let alive = true;
    const applyState = (next: boolean) => {
      if (!alive) return;
      setRawFullscreen(next);
      document.documentElement.setAttribute(
        "data-fullscreen",
        next ? "true" : "false",
      );
    };

    const syncFullscreen = () => {
      if (isWailsDesktop()) {
        void Window.IsFullscreen()
          .then((fs) => applyState(Boolean(fs) || detectDOMFullscreen()))
          .catch(() => applyState(detectDOMFullscreen()));
        return;
      }
      applyState(detectDOMFullscreen());
    };

    const initTimer = window.setTimeout(syncFullscreen, 0);
    window.addEventListener("resize", syncFullscreen);
    document.addEventListener("fullscreenchange", syncFullscreen);
    return () => {
      alive = false;
      window.clearTimeout(initTimer);
      window.removeEventListener("resize", syncFullscreen);
      document.removeEventListener("fullscreenchange", syncFullscreen);
    };
  }, [isMac]);

  return { isMac, dataPlatform, isFullscreen };
}
