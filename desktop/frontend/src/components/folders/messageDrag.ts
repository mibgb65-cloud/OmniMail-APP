import type { DragEvent, PointerEvent } from "react";

export const messageType = "application/x-omnimail-message";

export function mailDragProps(id: string) {
  return {
    draggable: true,
    onPointerDown(e: PointerEvent<HTMLDivElement>) {
      e.currentTarget.draggable =
        e.pointerType === "mouse" && !(e.target as Element).closest("button");
    },
    onDragStart(e: DragEvent<HTMLDivElement>) {
      e.dataTransfer.setData(messageType, id);
      e.dataTransfer.effectAllowed = "move";
    },
  };
}
