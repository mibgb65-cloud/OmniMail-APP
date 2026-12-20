import { Button } from "../ui/button";
import { Window } from "@wailsio/runtime";
import { type MouseEvent, useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { usesNativeWindowFrame } from "../../utils/platform";

const INTERACTIVE_SELECTOR =
  "button, input, textarea, a, label, .topbar-search-wrap, .theme-segmented, .win-controls";

export function handleDragRegionDoubleClick(e: MouseEvent<HTMLElement>) {
  const target = e.target as HTMLElement | null;
  if (target?.closest(INTERACTIVE_SELECTOR)) {
    return;
  }
  void Window.ToggleMaximise().catch(() => undefined);
}

function WinGlyph({ kind }: { kind: "min" | "max" | "restore" | "close" }) {
  if (kind === "min") {
    return (
      <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
        <path d="M0.5 5H9.5" stroke="currentColor" strokeWidth="1" />
      </svg>
    );
  }
  if (kind === "max") {
    return (
      <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
        <rect
          x="0.5"
          y="0.5"
          width="9"
          height="9"
          rx="1"
          fill="none"
          stroke="currentColor"
          strokeWidth="1"
        />
      </svg>
    );
  }
  if (kind === "restore") {
    return (
      <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
        <rect
          x="0.5"
          y="2.5"
          width="7"
          height="7"
          rx="0.8"
          fill="none"
          stroke="currentColor"
          strokeWidth="1"
        />
        <path
          d="M2.5 2.5V1.3C2.5 0.86 2.86 0.5 3.3 0.5H8.7C9.14 0.5 9.5 0.86 9.5 1.3V6.7C9.5 7.14 9.14 7.5 8.7 7.5H7.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="1"
        />
      </svg>
    );
  }
  return (
    <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
      <path
        d="M1 1L9 9M9 1L1 9"
        stroke="currentColor"
        strokeWidth="1.05"
        strokeLinecap="round"
      />
    </svg>
  );
}

export function WindowControls() {
  const { toastStore, updateStore } = useApp();
  const { t } = useI18n();
  const nativeFrame = usesNativeWindowFrame(updateStore?.buildInfo?.platform);
  const [isMaximised, setIsMaximised] = useState(false);

  useEffect(() => {
    if (nativeFrame) return;
    let active = true;
    const syncState = () => {
      void Window.IsMaximised()
        .then((val) => {
          if (!active) return;
          setIsMaximised(val);
          document.documentElement.dataset.windowMaximised = val
            ? "true"
            : "false";
        })
        .catch(() => undefined);
    };
    const syncFocus = () => {
      document.documentElement.dataset.windowFocused = document.hasFocus()
        ? "true"
        : "false";
    };
    syncState();
    syncFocus();
    window.addEventListener("resize", syncState);
    window.addEventListener("focus", syncFocus);
    window.addEventListener("blur", syncFocus);
    return () => {
      active = false;
      window.removeEventListener("resize", syncState);
      window.removeEventListener("focus", syncFocus);
      window.removeEventListener("blur", syncFocus);
      delete document.documentElement.dataset.windowMaximised;
      delete document.documentElement.dataset.windowFocused;
    };
  }, [nativeFrame]);

  if (nativeFrame) {
    return null;
  }

  const handleWindowAction = async (action: "min" | "max" | "close") => {
    try {
      if (action === "min") {
        await Window.Minimise();
      } else if (action === "max") {
        await Window.ToggleMaximise();
        const next = await Window.IsMaximised();
        setIsMaximised(next);
        document.documentElement.dataset.windowMaximised = next
          ? "true"
          : "false";
      } else {
        await Window.Close();
      }
    } catch {
      toastStore.pushToast({
        tone: "info",
        title: t("topbar.webPreviewWindowToast"),
      });
    }
  };

  const maxLabel = isMaximised ? t("topbar.restoreDown") : t("topbar.maximize");

  return (
    <div className="win-controls">
      <Button
        variant="icon"
        className="win-ctrl-btn win-ctrl-min"
        onClick={() => void handleWindowAction("min")}
        aria-label={t("topbar.minimize")}
      >
        <WinGlyph kind="min" />
      </Button>
      <Button
        variant="icon"
        className="win-ctrl-btn win-ctrl-max"
        onClick={() => void handleWindowAction("max")}
        aria-label={maxLabel}
      >
        <WinGlyph kind={isMaximised ? "restore" : "max"} />
      </Button>
      <Button
        variant="icon"
        className="win-ctrl-btn win-ctrl-close win-close-btn"
        onClick={() => void handleWindowAction("close")}
        aria-label={t("topbar.closeWindow")}
      >
        <WinGlyph kind="close" />
      </Button>
    </div>
  );
}
