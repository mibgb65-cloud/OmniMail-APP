import Image from "@tiptap/extension-image";
import { sanitizeImageWidth } from "../composeStyleSanitizer.ts";

/**
 * 扩展 TipTap Image 节点：保留草稿内嵌图 data-cid 与安全宽度（像素/百分比），
 * 同时仅渲染已校验的 src/data-cid/alt/width/style，确保草稿预览与发信 MIME 兼容。
 */
export const ComposeInlineImage = Image.extend({
  inline: true,
  group: "inline",
  draggable: true,

  addAttributes() {
    return {
      ...this.parent?.(),
      "data-cid": {
        default: null,
        parseHTML: (el) => el.getAttribute("data-cid"),
        renderHTML: (attrs) =>
          attrs["data-cid"] ? { "data-cid": String(attrs["data-cid"]) } : {},
      },
      width: {
        default: null,
        parseHTML: (el) => {
          const fromStyle = el.style?.width ?? "";
          const fromAttr = el.getAttribute("width") ?? "";
          return sanitizeImageWidth(fromStyle || fromAttr);
        },
        renderHTML: (attrs) => {
          const safe = sanitizeImageWidth(String(attrs.width ?? ""));
          const fit = "max-width: 100%; height: auto";
          if (!safe) return { style: fit };
          return { width: safe, style: `width: ${safe}; ${fit}` };
        },
      },
    };
  },
});
