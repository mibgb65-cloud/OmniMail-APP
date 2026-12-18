import { act, StrictMode } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, expect, it, vi } from "vitest";
import { AttachmentPreviewModal } from "../src/components/overlays/AttachmentModals";
import { ReaderAttachmentsSection } from "../src/components/mail/reader/ReaderAttachmentsSection";
import { ChatBubbleAttachments } from "../src/components/mail/chat/ChatBubbleAttachments";
import type { ChatBubble } from "../src/types/chat";
import type { AttachmentItem } from "../src/types/mail";

const setOverlay = vi.fn();
const { downloadAttachment, openAttachment, saveAttachmentAs } = vi.hoisted(
  () => ({
    downloadAttachment: vi.fn(),
    openAttachment: vi.fn(),
    saveAttachmentAs: vi.fn(),
  }),
);
const reloadMessages = vi.fn();
vi.mock("@wailsio/runtime", () => ({ Events: { On: () => () => {} } }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { activeProfileId: "local", setOverlay },
    mailStore: { reloadMessages },
    toastStore: { pushToast: vi.fn() },
  }),
}));
vi.mock("../src/services/backendClient", () => ({
  mailApi: { downloadAttachment, openAttachment, saveAttachmentAs },
}));

const a: AttachmentItem = {
  id: "first",
  name: "same.xlsx",
  kind: "other",
  ext: "xlsx",
  status: "ready",
  sizeText: "1 KB",
  sizeBytes: 1024,
  previewUrl: "https://remote.invalid/test",
};
const b = { ...a, id: "second" };
const attachments = [a, b];
const props = {
  attachment: a,
  attachments,
  profileId: "local",
  mailSubject: "test",
};
const fetchPreview = vi.fn();
let root: Root;
function sheet(value: string) {
  return Response.json({
    kind: "sheet",
    pages: [
      { name: "A", rows: [[value]] },
      { name: "B", rows: [["其他"]] },
    ],
  });
}
beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.stubGlobal("fetch", fetchPreview);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
  vi.resetAllMocks();
});

it("阅读区和对话的文档进入同一预览器，点击时不会启动外部应用", async () => {
  await act(async () =>
    root.render(
      <ReaderAttachmentsSection attachments={attachments} mailSubject="test" />,
    ),
  );
  act(() =>
    document.querySelector<HTMLButtonElement>(".attachment-open")!.click(),
  );
  expect(setOverlay).toHaveBeenLastCalledWith({
    type: "attachment-preview",
    ...props,
  });
  await act(async () =>
    root.render(
      <ChatBubbleAttachments
        bubble={{ attachments, subject: "test" } as ChatBubble}
      />,
    ),
  );
  act(() =>
    document.querySelector<HTMLButtonElement>(".chat-att-card-main")!.click(),
  );
  expect(setOverlay).toHaveBeenCalledTimes(2);
  expect(setOverlay).toHaveBeenLastCalledWith({
    type: "attachment-preview",
    ...props,
  });
  expect(openAttachment).not.toHaveBeenCalled();
});

it("快速切换同名附件会隔离旧响应，保存和切换工作表使用当前文件", async () => {
  const first = Promise.withResolvers<Response>();
  fetchPreview
    .mockReturnValueOnce(first.promise)
    .mockResolvedValueOnce(sheet("第二份"));
  await act(async () =>
    root.render(
      <StrictMode>
        <AttachmentPreviewModal {...props} />
      </StrictMode>,
    ),
  );
  expect(fetchPreview.mock.calls[0][0]).toBe(
    "/omnimail-preview/first?profile=local",
  );
  await act(async () =>
    document.querySelectorAll<HTMLButtonElement>(".doc-file")[1].click(),
  );
  expect(fetchPreview.mock.calls[0][1].signal.aborted).toBe(true);
  await act(async () => first.resolve(sheet("第一份")));
  expect(document.querySelector(".doc-grid td")?.textContent).toBe("第二份");
  await act(async () =>
    document.querySelectorAll<HTMLButtonElement>(".doc-tabs button")[1].click(),
  );
  expect(document.querySelector(".doc-grid td")?.textContent).toBe("其他");
  await act(async () =>
    document
      .querySelector<HTMLButtonElement>(".doc-header .btn-primary")!
      .click(),
  );
  expect(saveAttachmentAs).toHaveBeenCalledWith("second");
});

it("失效缓存按需恢复，跨空间不读取内容", async () => {
  fetchPreview
    .mockResolvedValueOnce(new Response(null, { status: 404 }))
    .mockResolvedValueOnce(sheet("已恢复"));
  downloadAttachment.mockResolvedValueOnce(a);
  await act(async () =>
    root.render(<AttachmentPreviewModal {...props} profileId="other" />),
  );
  expect(fetchPreview).not.toHaveBeenCalled();
  await act(async () => root.render(<AttachmentPreviewModal {...props} />));
  expect(downloadAttachment).toHaveBeenCalledTimes(1);
  expect(document.body.textContent).toContain("已恢复");
});
