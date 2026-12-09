import { createElement } from "react";
import type { Options } from "react-markdown";
import remarkGfm from "remark-gfm";

export const aiMarkdownOptions = {
  skipHtml: true,
  remarkPlugins: [remarkGfm],
  components: {
    // AI 输出不执行 HTML、不加载远程图片，也不直接打开模型生成的链接。
    a: ({ children }) => createElement("span", null, children),
    img: ({ alt }) => (alt ? createElement("span", null, alt) : null),
    table: ({ children }) =>
      createElement(
        "div",
        { className: "ai-markdown-table-wrap" },
        createElement("table", null, children),
      ),
    input: ({ type, checked }) =>
      type === "checkbox"
        ? createElement(
            "span",
            {
              className: `ai-md-task-box${checked ? " is-checked" : ""}`,
              "aria-hidden": "true",
            },
            checked ? "✓" : "",
          )
        : null,
  },
} satisfies Options;
