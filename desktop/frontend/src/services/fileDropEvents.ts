import { Events } from "@wailsio/runtime";
import { isWailsDesktop } from "../state/storageHelpers";

export const DESKTOP_FILES_DROPPED_EVENT = "omnimail:desktop:files-dropped";
export const NATIVE_DRAG_STATE_EVENT = "omnimail:native-drag-state";
export const WAILS_DROP_ACTIVE_CLASS = "file-drop-target-active";

export type FileDropTargetKind = "compose" | "chat-capsule" | "agent-composer";

export interface DesktopDroppedFileDTO {
  path: string;
  name: string;
  sizeBytes: number;
  sizeText: string;
  mimeType: string;
}

export interface DesktopFilesDroppedEvent {
  target: string;
  shiftKey: boolean;
  files: DesktopDroppedFileDTO[];
}

export interface NativeDragStateDetail {
  x: number;
  y: number;
  shift: boolean;
  active: boolean;
}

declare global {
  interface Window {
    __omnimailSyncNativeDrag?: (
      x: number,
      y: number,
      shift: boolean,
      active: boolean,
    ) => void;
  }
}

const INLINE_IMAGE_MIME_RE = /^image\/(png|jpe?g|gif|webp|bmp|avif)$/i;
const INLINE_IMAGE_EXT_RE = /\.(png|jpe?g|gif|webp|bmp|avif)$/i;

export function isInlineImageCandidate(
  mimeType?: string,
  filename?: string,
): boolean {
  const cleanMime = (mimeType ?? "").trim();
  if (cleanMime && INLINE_IMAGE_MIME_RE.test(cleanMime)) {
    return true;
  }
  return INLINE_IMAGE_EXT_RE.test((filename ?? "").trim());
}

export function ensureNativeDragBridgeInstalled(): void {
  if (typeof window === "undefined") return;
  if (!window.__omnimailSyncNativeDrag) {
    window.__omnimailSyncNativeDrag = (x, y, shift, active) => {
      window.dispatchEvent(
        new CustomEvent<NativeDragStateDetail>(NATIVE_DRAG_STATE_EVENT, {
          detail: { x, y, shift, active },
        }),
      );
    };
  }
}

ensureNativeDragBridgeInstalled();

export function subscribeDesktopFileDrops(
  target: FileDropTargetKind,
  onFilesDropped: (payload: DesktopFilesDroppedEvent) => void,
): () => void {
  const handlePayload = (raw: unknown) => {
    const data = raw as Partial<DesktopFilesDroppedEvent> | null | undefined;
    if (!data || data.target !== target || !Array.isArray(data.files)) {
      return;
    }
    if (data.files.length === 0) return;
    onFilesDropped({
      target: data.target,
      shiftKey: Boolean(data.shiftKey),
      files: data.files,
    });
  };

  const offWails = isWailsDesktop()
    ? Events.On(DESKTOP_FILES_DROPPED_EVENT, (ev) => handlePayload(ev?.data))
    : undefined;

  const onDomCustom = (ev: Event) => {
    handlePayload((ev as CustomEvent<DesktopFilesDroppedEvent>).detail);
  };
  if (typeof window !== "undefined") {
    window.addEventListener(DESKTOP_FILES_DROPPED_EVENT, onDomCustom);
  }

  return () => {
    offWails?.();
    if (typeof window !== "undefined") {
      window.removeEventListener(DESKTOP_FILES_DROPPED_EVENT, onDomCustom);
    }
  };
}

export function observeWailsDropTargetActive(
  element: HTMLElement | null,
  onActiveChange: (active: boolean) => void,
): () => void {
  if (!element || typeof MutationObserver === "undefined") {
    return () => undefined;
  }
  let lastActive = element.classList.contains(WAILS_DROP_ACTIVE_CLASS);
  const observer = new MutationObserver(() => {
    const nextActive = element.classList.contains(WAILS_DROP_ACTIVE_CLASS);
    if (nextActive !== lastActive) {
      lastActive = nextActive;
      onActiveChange(nextActive);
    }
  });
  observer.observe(element, {
    attributes: true,
    attributeFilter: ["class"],
  });
  return () => observer.disconnect();
}
