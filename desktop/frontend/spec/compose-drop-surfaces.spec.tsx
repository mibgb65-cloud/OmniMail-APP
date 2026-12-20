import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ComposeEditor } from "../src/components/compose/ComposeEditor";
import { useChatFileDrop } from "../src/components/mail/chat/useChatFileDrop";
import { DESKTOP_FILES_DROPPED_EVENT } from "../src/services/fileDropEvents";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";

const append = vi.fn(() => 30);
const addToChat = vi.fn();
const draft = {
  id: "draft-current",
  accountId: "mailbox",
  mode: "new",
  minimized: false,
  to: [],
  cc: [],
  bcc: [],
  attachments: [],
  body: "",
  subject: "",
  savedAt: "09:30",
};
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    viewport: "wide",
    workspace: { accounts: [], contacts: [], settings: INITIAL_SETTINGS },
    composeStore: { draft, appendDraftAttachments: append },
    toastStore: { pushToast: vi.fn() },
  }),
}));
vi.mock("../src/state/ChatViewContext", () => ({
  useChatView: () => ({ mergeNativeDroppedCapsuleFiles: addToChat }),
}));
vi.mock("../src/components/compose/LazyComposeEditor", () => ({
  LazyComposeEditor: () => null,
}));

function ChatTarget() {
  const props = useChatFileDrop();
  return <div {...props} />;
}

let root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

it.each([false, true])(
  "写信弹窗模式为 %s 时按拖放目标隔离草稿和对话附件",
  async (popup) => {
    await act(async () =>
      root.render(
        <>
          <ComposeEditor popup={popup} />
          <ChatTarget />
        </>,
      ),
    );
    const surface = popup ? ".compose-modal-card" : ".compose-pane";
    expect(
      document.querySelector(surface)?.getAttribute("data-file-drop-target"),
    ).toBe("compose");
    const files = [
      {
        name: "demo.pdf",
        sizeBytes: 30,
        path: "/demo.pdf",
        mimeType: "application/pdf",
      },
    ];
    const drop = (target: string) =>
      act(() => {
        window.dispatchEvent(
          new CustomEvent(DESKTOP_FILES_DROPPED_EVENT, {
            detail: { target, files },
          }),
        );
      });
    drop("compose");
    expect(append).toHaveBeenCalledWith(
      [expect.objectContaining({ name: "demo.pdf", filePath: "/demo.pdf" })],
      draft.id,
    );
    expect(addToChat).not.toHaveBeenCalled();
    drop("chat-capsule");
    expect(addToChat).toHaveBeenCalledWith(files);
    expect(append).toHaveBeenCalledTimes(1);
  },
);
