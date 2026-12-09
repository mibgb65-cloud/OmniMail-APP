import { useCallback, useState, type RefObject } from "react";
import type {
  ComposeLinkDraft,
  ComposeRichEditorHandle,
} from "./composeEditorTypes";

const EMPTY_LINK_DRAFT: ComposeLinkDraft = {
  href: "",
  text: "",
  editingExisting: false,
};

export function useComposeLinkPopoverState(
  editorHandleRef: RefObject<ComposeRichEditorHandle | null>,
) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState<ComposeLinkDraft>(EMPTY_LINK_DRAFT);

  const openPopover = useCallback(() => {
    editorHandleRef.current?.saveSelection();
    setDraft(editorHandleRef.current?.getActiveLink() ?? EMPTY_LINK_DRAFT);
    setOpen(true);
  }, [editorHandleRef]);

  const closePopover = useCallback(() => setOpen(false), []);

  const confirmLink = useCallback(
    (url: string, text: string) => {
      editorHandleRef.current?.insertLink(url, text);
      setOpen(false);
    },
    [editorHandleRef],
  );

  const removeLink = useCallback(() => {
    editorHandleRef.current?.removeLink();
    setOpen(false);
  }, [editorHandleRef]);

  return { open, draft, openPopover, closePopover, confirmLink, removeLink };
}
