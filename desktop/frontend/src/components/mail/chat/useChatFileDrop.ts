import { useState, type HTMLAttributes } from "react";
import { useChatView } from "../../../state/ChatViewContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { useNativeFileDropSurface } from "../../../state/useNativeFileDropSurface";

export function useChatFileDrop() {
  const chat = useChatView();
  const [dragOver, setDragOver] = useState(false);
  const { setDropTargetEl, nativeDragging, clearNativeDrag } =
    useNativeFileDropSurface("chat-capsule", (payload) => {
      setDragOver(false);
      chat.mergeNativeDroppedCapsuleFiles(payload.files);
    });

  const handlers: HTMLAttributes<HTMLDivElement> = {
    onDragOver(event) {
      if (event.dataTransfer.types.includes("Files")) {
        event.preventDefault();
        event.dataTransfer.dropEffect = "copy";
        setDragOver(true);
      }
    },
    onDragLeave: () => setDragOver(false),
    onDrop(event) {
      setDragOver(false);
      clearNativeDrag();
      if (!event.dataTransfer.files.length) return;
      event.preventDefault();
      if (!isWailsDesktop()) {
        void chat.uploadCapsuleFiles(event.dataTransfer.files, false);
      }
    },
  };
  return {
    ...handlers,
    ref: setDropTargetEl,
    "data-file-drop-target": "chat-capsule",
    className:
      dragOver || nativeDragging
        ? "chat-composer-capsule is-drag-over"
        : "chat-composer-capsule",
  };
}
