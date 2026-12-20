import type { Editor } from "@tiptap/react";
import { useCallback, useEffect, useState, type RefObject } from "react";
import { editableImages, resizeBodyImages } from "./resizeBodyImages";

export interface SelectedImageOverlay {
  top: number;
  left: number;
  width: string;
  count: number;
}

export function useComposeImageOverlay(
  wrapRef: RefObject<HTMLDivElement | null>,
  editor: Editor | null,
  readOnly: boolean,
) {
  const [overlay, setOverlay] = useState<SelectedImageOverlay | null>(null);

  const syncOverlay = useCallback(() => {
    if (!editor || editor.isDestroyed || readOnly || !wrapRef.current) {
      setOverlay(null);
      return;
    }
    if (!editor.isActive("image")) {
      setOverlay(null);
      return;
    }
    const { from } = editor.state.selection;
    const domNode = editor.view.nodeDOM(from);
    const imgEl =
      domNode instanceof HTMLImageElement
        ? domNode
        : domNode instanceof HTMLElement
          ? domNode.querySelector("img")
          : null;
    if (!imgEl) {
      setOverlay(null);
      return;
    }
    const wrapRect = wrapRef.current.getBoundingClientRect();
    const imgRect = imgEl.getBoundingClientRect();
    const attrs = editor.getAttributes("image") as Record<string, unknown>;
    const width = typeof attrs.width === "string" ? attrs.width : "";
    const positions = editableImages(editor);
    setOverlay({
      top: Math.max(
        4,
        imgRect.top - wrapRect.top + wrapRef.current.scrollTop + 6,
      ),
      left: Math.max(
        4,
        Math.min(wrapRect.width - 410, imgRect.left - wrapRect.left + 6),
      ),
      width,
      count: positions.includes(from) ? positions.length : 0,
    });
  }, [editor, readOnly, wrapRef]);

  useEffect(() => {
    if (!editor || editor.isDestroyed) return;
    editor.on("selectionUpdate", syncOverlay);
    editor.on("transaction", syncOverlay);
    return () => {
      editor.off("selectionUpdate", syncOverlay);
      editor.off("transaction", syncOverlay);
    };
  }, [editor, syncOverlay]);

  const setImageWidth = useCallback(
    (width: string | null) => {
      if (!editor || editor.isDestroyed || readOnly) return;
      const { from } = editor.state.selection;
      if (editor.state.doc.nodeAt(from)?.type.name !== "image") return;
      editor.view.dispatch(
        editor.state.tr.setNodeAttribute(from, "width", width),
      );
      window.requestAnimationFrame(syncOverlay);
    },
    [editor, readOnly, syncOverlay],
  );

  const removeSelectedImage = useCallback(() => {
    if (!editor || editor.isDestroyed || readOnly) return;
    editor.chain().focus().deleteSelection().run();
    setOverlay(null);
  }, [editor, readOnly]);

  const clearOverlay = useCallback(() => setOverlay(null), []);

  const applyToAll = () => {
    if (editor && !editor.isDestroyed && !readOnly && overlay?.count) {
      resizeBodyImages(editor, overlay.width || null);
    }
  };
  return {
    overlay,
    setImageWidth,
    applyToAll,
    removeSelectedImage,
    clearOverlay,
  };
}
