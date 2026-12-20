import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, expect, it, vi } from "vitest";
import { LazyComposeEditor } from "../src/components/compose/LazyComposeEditor";
import type { ComposeRichEditorHandle } from "../src/components/compose/ComposeRichEditor";
import { setCurrentLanguage } from "../src/i18n";

(
  globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
).IS_REACT_ACT_ENVIRONMENT = true;

afterEach(() => {
  document.body.innerHTML = "";
});

it("富文本编辑器按需首次加载可恢复草稿，并在切换草稿时同步正文", async () => {
  setCurrentLanguage("zh-CN");
  const container = document.createElement("div");
  document.body.appendChild(container);
  const root = createRoot(container);
  const handleRef: { current: ComposeRichEditorHandle | null } = {
    current: null,
  };
  const props = {
    placeholder: "输入正文",
    ariaLabel: "邮件正文",
    editorHandleRef: handleRef,
    onChange: vi.fn(),
    onActiveFormatsChange: vi.fn(),
    onRequestSend: vi.fn(),
    onRequestLink: vi.fn(),
    onPasteImageFile: vi.fn(),
  };
  try {
    await act(async () => {
      root.render(
        <LazyComposeEditor
          {...props}
          draftId="draft-a"
          body="恢复的草稿"
          bodyHtml="<p><strong>恢复的草稿</strong></p>"
          readOnly={false}
        />,
      );
    });
    await vi.waitFor(
      () => {
        expect(container.querySelector(".compose-editor")).not.toBeNull();
        expect(container.textContent).toContain("恢复的草稿");
        expect(container.innerHTML).toContain("<strong>恢复的草稿</strong>");
      },
      { timeout: 15000 },
    );
    await act(async () => {
      root.render(
        <LazyComposeEditor
          {...props}
          draftId="draft-b"
          body="第二份草稿"
          bodyHtml=""
          readOnly={false}
        />,
      );
    });
    await vi.waitFor(
      () => {
        expect(container.textContent).toContain("第二份草稿");
        expect(container.textContent).not.toContain("恢复的草稿");
      },
      { timeout: 15000 },
    );
  } finally {
    await act(async () => root.unmount());
    container.remove();
  }
}, 20000);
