import { useCallback, useRef, useState, type DragEvent } from "react";
import { isWailsDesktop } from "../../state/storageHelpers";
import { useNativeFileDropSurface } from "../../state/useNativeFileDropSurface";
import type { useOmniUploads } from "./omni/useOmniUploads";

type UploadStage = Pick<ReturnType<typeof useOmniUploads>, "stage">;

function hasFileTransfer(dt: DataTransfer | null): boolean {
  if (!dt) return false;
  return Array.from(dt.types ?? []).includes("Files");
}

export function useAgentComposerDrop(uploads: UploadStage, disabled = false) {
  const dragDepthRef = useRef(0);
  const [domDragging, setDomDragging] = useState(false);
  const { setDropTargetEl, nativeDragging, clearNativeDrag } =
    useNativeFileDropSurface("agent-composer", (payload) => {
      dragDepthRef.current = 0;
      setDomDragging(false);
      if (disabled) return;
      const paths = payload.files.map((file) => file.path).filter(Boolean);
      if (paths.length) void uploads.stage(paths);
    });

  const dragging = (domDragging || nativeDragging) && !disabled;

  const onDragEnter = useCallback(
    (e: DragEvent) => {
      if (disabled || !hasFileTransfer(e.dataTransfer)) return;
      e.preventDefault();
      dragDepthRef.current += 1;
      setDomDragging(true);
    },
    [disabled],
  );

  const onDragOver = useCallback(
    (e: DragEvent) => {
      if (disabled || !hasFileTransfer(e.dataTransfer)) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = "copy";
    },
    [disabled],
  );

  const onDragLeave = useCallback((e: DragEvent) => {
    if (!hasFileTransfer(e.dataTransfer)) return;
    e.preventDefault();
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1);
    if (dragDepthRef.current === 0) setDomDragging(false);
  }, []);

  const onDrop = useCallback(
    (e: DragEvent) => {
      dragDepthRef.current = 0;
      setDomDragging(false);
      clearNativeDrag();
      if (!hasFileTransfer(e.dataTransfer)) return;
      e.preventDefault();
      if (disabled || isWailsDesktop()) return;
      const paths = Array.from(e.dataTransfer.files ?? [])
        .map((file) => (file as File & { path?: string }).path?.trim() ?? "")
        .filter(Boolean);
      if (paths.length) void uploads.stage(paths);
    },
    [clearNativeDrag, disabled, uploads],
  );

  return {
    dragging,
    dropZoneProps: {
      ref: setDropTargetEl,
      "data-file-drop-target": "agent-composer" as const,
      className:
        "ai-composer agent-composer-box" + (dragging ? " is-drag-over" : ""),
      onDragEnter,
      onDragOver,
      onDragLeave,
      onDrop,
    },
  };
}
