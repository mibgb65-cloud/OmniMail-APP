import { Node } from "@tiptap/react";
import { sanitizeSignatureHtml } from "../composeRichHtml.ts";

/**
 * 保留邮件签名块容器（data-omnimail-signature="1"）与原始安全 HTML（含 table / 内联 style / logo），
 * 防止 TipTap StarterKit 剥离表格或自定义签名标记导致切号同步失效。
 */
export const ComposeSignatureNode = Node.create({
  name: "composeSignature",
  group: "block",
  atom: true,
  selectable: true,
  draggable: false,

  addAttributes() {
    return {
      accountId: {
        default: "",
        parseHTML: (el) => el.getAttribute("data-account-id") ?? "",
      },
      innerHtml: {
        default: "",
        parseHTML: (el) => sanitizeSignatureHtml(el.innerHTML),
      },
    };
  },

  parseHTML() {
    return [{ tag: 'div[data-omnimail-signature="1"]' }];
  },

  renderHTML({ node }) {
    const dom = document.createElement("div");
    dom.setAttribute("data-omnimail-signature", "1");
    const accId = String(node.attrs.accountId ?? "").trim();
    if (accId) {
      dom.setAttribute("data-account-id", accId);
    }
    dom.innerHTML = sanitizeSignatureHtml(String(node.attrs.innerHtml ?? ""));
    return dom;
  },

  addNodeView() {
    return ({ node }) => {
      const dom = document.createElement("div");
      dom.setAttribute("data-omnimail-signature", "1");
      dom.contentEditable = "false";
      const accId = String(node.attrs.accountId ?? "").trim();
      if (accId) {
        dom.setAttribute("data-account-id", accId);
      }
      dom.innerHTML = sanitizeSignatureHtml(String(node.attrs.innerHtml ?? ""));
      return { dom };
    };
  },
});
