import type { Editor } from "@tiptap/react";

// 只在正文里找本机内嵌图。签名、引用里的图片保留原排版。
export function editableImages(editor: Editor) {
  const positions: number[] = [];
  editor.state.doc.descendants((node, pos) => {
    if (
      node.type.name === "composeSignature" ||
      node.type.name === "blockquote"
    )
      return false;
    if (
      node.type.name === "image" &&
      (node.attrs["data-cid"] ||
        String(node.attrs.src).startsWith("/omnimail-cid/"))
    )
      positions.push(pos);
  });
  return positions;
}

// 合并成一次编辑，方便用户一次撤销。
export function resizeBodyImages(editor: Editor, width: string | null) {
  const tr = editor.state.tr;
  for (const pos of editableImages(editor)) {
    const node = tr.doc.nodeAt(pos);
    if (node && node.attrs.width !== width)
      tr.setNodeAttribute(pos, "width", width);
  }
  if (tr.docChanged) editor.view.dispatch(tr);
}
