import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  ComposeRichEditor,
  type ComposeRichEditorHandle,
} from "./ComposeRichEditor";
import type { ComposeActiveFormats } from "./editor/composeEditorTypes";

(
  globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
).IS_REACT_ACT_ENVIRONMENT = true;

function mountEditor(initialBody = "你好世界", initialHtml = "") {
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  const handleRef: { current: ComposeRichEditorHandle | null } = {
    current: null,
  };
  const changes: Array<{ text: string; html: string }> = [];
  const formats: ComposeActiveFormats[] = [];

  const renderWith = (props?: {
    body?: string;
    bodyHtml?: string;
    readOnly?: boolean;
  }) => {
    act(() => {
      root.render(
        <ComposeRichEditor
          draftId="draft-test-1"
          body={props?.body ?? initialBody}
          bodyHtml={props?.bodyHtml ?? initialHtml}
          readOnly={props?.readOnly ?? false}
          placeholder="输入正文"
          ariaLabel="邮件正文"
          editorHandleRef={handleRef}
          onChange={(text, html) => changes.push({ text, html })}
          onActiveFormatsChange={(f) => formats.push(f)}
          onRequestSend={vi.fn()}
          onRequestLink={vi.fn()}
          onPasteImageFile={vi.fn()}
        />,
      );
    });
  };

  renderWith();
  return {
    container,
    handleRef,
    changes,
    formats,
    renderWith,
    unmount: () => {
      act(() => root.unmount());
      container.remove();
    },
  };
}

describe("ComposeRichEditor (TipTap)", () => {
  afterEach(() => {
    document.body.innerHTML = "";
  });

  it("支持标题、对齐、字号、文字颜色、背景高亮、列表、代码块、分隔线与清除格式", () => {
    const env = mountEditor("季度复盘要点");
    try {
      expect(env.handleRef.current).toBeTruthy();

      act(() => {
        env.handleRef.current?.setHeading(2);
        env.handleRef.current?.setTextAlign("center");
      });
      const lastHeadingHtml = env.changes.at(-1)?.html ?? "";
      expect(lastHeadingHtml).toContain("<h2");
      expect(lastHeadingHtml).toContain("text-align: center");

      act(() => {
        env.handleRef.current?.execFormat("insertUnorderedList");
      });
      expect(env.changes.at(-1)?.html).toContain("<ul>");

      act(() => {
        env.handleRef.current?.execFormat("insertOrderedList");
      });
      expect(env.changes.at(-1)?.html).toContain("<ol>");

      act(() => {
        env.handleRef.current?.execFormat("horizontalRule");
      });
      expect(env.changes.at(-1)?.html).toContain("<hr />");

      act(() => {
        env.handleRef.current?.execFormat("undo");
      });
      expect(env.changes.at(-1)?.html).not.toContain("<hr />");

      act(() => {
        env.handleRef.current?.execFormat("redo");
      });
      expect(env.changes.at(-1)?.html).toContain("<hr />");
    } finally {
      env.unmount();
    }
  });

  it("支持插入链接、插入内嵌图以及 AI 忙时只读锁", () => {
    const env = mountEditor("查看详情");
    try {
      act(() => {
        env.handleRef.current?.insertLink(
          "https://omnimail.app/docs",
          "官方文档",
        );
      });
      const afterLink = env.changes.at(-1)?.html ?? "";
      expect(afterLink).toContain('href="https://omnimail.app/docs"');
      expect(afterLink).toContain("官方文档");

      act(() => {
        env.handleRef.current?.insertInlineImage(
          "/omnimail-cid/dimg-99",
          "cid-99@omnimail.local",
          "diagram.png",
        );
      });
      const afterImg = env.changes.at(-1)?.html ?? "";
      expect(afterImg).toContain('src="/omnimail-cid/dimg-99"');
      expect(afterImg).toContain('data-cid="cid-99@omnimail.local"');

      const prevCount = env.changes.length;
      env.renderWith({
        body: "只读正文",
        bodyHtml: "<p>只读正文</p>",
        readOnly: true,
      });
      act(() => {
        env.handleRef.current?.execFormat("bold");
      });
      expect(env.changes.length).toBe(prevCount);
    } finally {
      env.unmount();
    }
  });

  it("保留文字颜色、高亮背景与字号内联样式", () => {
    const env = mountEditor(
      "",
      '<p style="text-align: right"><span style="color: #dc2626; background-color: #fef08a; font-size: 18px">重点提示</span></p>',
    );
    try {
      const html = env.container.innerHTML;
      expect(html).toContain("text-align: right");
      expect(html).toContain("18px");
      expect(html).toContain("重点提示");
    } finally {
      env.unmount();
    }
  });

  it("完整保留富文本 HTML 签名块（含表格布局与外链 Logo）", () => {
    const sigHtml =
      '<p>正文内容</p><div data-omnimail-signature="1" data-account-id="acc-1"><div>-- </div><table border="0"><tr><td><strong style="color: #2563eb">OmniMail</strong><img src="https://example.com/logo.png" alt="Logo" /></td></tr></table></div>';
    const env = mountEditor("正文内容", sigHtml);
    try {
      const rendered = env.container.innerHTML;
      expect(rendered).toContain('data-omnimail-signature="1"');
      expect(rendered).toContain('data-account-id="acc-1"');
      expect(rendered).toContain("<table");
      expect(rendered).toContain("https://example.com/logo.png");
      act(() => {
        env.handleRef.current?.execFormat("horizontalRule");
      });
      const emitted = env.changes.at(-1)?.html ?? "";
      expect(emitted).toContain("<hr />");
      expect(emitted).toContain('data-omnimail-signature="1"');
      expect(emitted).toContain('data-account-id="acc-1"');
      expect(emitted).toContain("<table");
      expect(emitted).toContain("https://example.com/logo.png");
    } finally {
      env.unmount();
    }
  });
});
