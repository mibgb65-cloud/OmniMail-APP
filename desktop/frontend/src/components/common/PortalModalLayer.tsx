import { useEffect, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useValuePresence } from "../../state/usePresence";

const PORTAL_MODAL_EXIT_MS = 180;

export function PortalModalLayer<T>({
  value,
  onClose,
  closeDisabled = false,
  children,
}: {
  value: T | null | undefined;
  onClose: () => void;
  closeDisabled?: boolean;
  children: (rendered: T) => ReactNode;
}) {
  const normalized = value ?? null;
  const { rendered, closing } = useValuePresence(
    normalized,
    PORTAL_MODAL_EXIT_MS,
  );
  const isOpen = normalized !== null;

  useEffect(() => {
    if (!isOpen || closeDisabled) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      if (
        document.querySelector(
          '.dt-picker-popover:not([data-closing="true"]), [data-omnimail-popover="select"]:not([data-closing="true"])',
        )
      ) {
        return;
      }
      e.preventDefault();
      e.stopImmediatePropagation();
      onClose();
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [closeDisabled, isOpen, onClose]);

  if (!rendered || typeof document === "undefined") return null;

  return createPortal(
    <div
      className="overlay-motion-root"
      data-layer="overlay"
      data-closing={closing ? "true" : "false"}
    >
      {children(rendered)}
    </div>,
    document.body,
  );
}
