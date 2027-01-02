import { act, useLayoutEffect } from "react";
import { createRoot } from "react-dom/client";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import { ReaderOutboxBanners } from "../src/components/mail/reader/ReaderOutboxBanners";
import { SyncProgress } from "../src/components/overlays/mail-import/sync/SyncProgress";
import { useComposeStore } from "../src/state/useComposeStore";
import type { EmailAccount } from "../src/types/account";
import type { MailItem } from "../src/types/mail";
import { IDLE_MAIL_IMPORT_STATE } from "../src/types/mailImport";

const api = vi.hoisted(() => ({
  createDraft: vi.fn(),
  getDraft: vi.fn(),
  setOverlay: vi.fn(),
  pendingAccounts: vi.fn(),
  pushToast: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  composeApi: api,
  mailImportApi: api,
  parseBackendError: () => ({ message: "error" }),
}));
vi.mock("../src/state/storageHelpers", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => true,
}));
const accounts = [
  { id: "a", email: "a@example.test", protocol: "imap" },
] as EmailAccount[];
const folder = {
  id: "imap:demo",
  accountId: "a",
  path: "客户/合同",
  delimiter: "/",
};
let compose: ReturnType<typeof useComposeStore>;
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts, folders: [folder], setOverlay: api.setOverlay },
    composeStore: {
      openPrefilledCompose: (
        ...args: Parameters<typeof compose.openPrefilledCompose>
      ) => compose.openPrefilledCompose(...args),
      openSavedDraft: (id: string) => compose.openSavedDraft(id),
    },
    toastStore: { pushToast: api.pushToast },
  }),
}));
let root: ReturnType<typeof createRoot>;
let host: HTMLElement;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.resetAllMocks();
  host = document.createElement("div");
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});

function DraftReader({ id }: { id: string }) {
  const store = useComposeStore(accounts, "a", "main");
  useLayoutEffect(() => {
    compose = store;
  });
  const mail = {
    id,
    accountId: "a",
    subject: "Offer",
    snippet: "Short",
    folder: "drafts",
  } as MailItem;
  return <ReaderOutboxBanners mail={mail} />;
}

it("编辑导入的草稿时打开含完整正文的副本，原生草稿继续从原记录打开", async () => {
  await act(async () => root.render(<DraftReader id="msg-1" />));
  expect(host.textContent).toContain("编辑副本");
  api.createDraft.mockResolvedValue({
    id: "copy",
    accountId: "a",
    mode: "new",
    to: ["recipient@example.test"],
    cc: [],
    bcc: [],
    subject: "Offer",
    body: "Full copy",
    attachments: [],
    minimized: true,
  });
  await act(async () => host.querySelector("button")!.click());
  expect(api.createDraft).toHaveBeenCalledExactlyOnceWith(
    expect.objectContaining({
      mode: "draft-copy",
      replyToMailId: "msg-1",
      accountId: "a",
    }),
  );
  expect(compose.draft).toMatchObject({
    id: "copy",
    body: "Full copy",
    minimized: false,
  });
  expect(api.getDraft).not.toHaveBeenCalled();
  expect(api.pushToast).not.toHaveBeenCalled();
  await act(async () => root.render(<DraftReader id="draftmsg-original" />));
  expect(host.textContent).toContain("继续编辑草稿");
  api.getDraft.mockResolvedValue(null);
  await act(async () => host.querySelector("button")!.click());
  expect(api.getDraft).toHaveBeenCalledExactlyOnceWith("draftmsg-original");
});

it("从文件夹结果重试只检查原目录，成功后不再提示同步整个账号", async () => {
  const job = {
    ...IDLE_MAIL_IMPORT_STATE,
    syncOnly: true,
    targetFolder: folder.id,
    accountId: "a",
    uploadTotal: 2,
  };
  await act(async () =>
    root.render(<SyncProgress job={{ ...job, status: "failed" }} />),
  );
  expect(host.textContent).toContain("客户 / 合同");
  expect(host.textContent).toContain("未能同步到邮箱");
  await act(async () => host.querySelector("button")!.click());
  expect(api.setOverlay).toHaveBeenCalledExactlyOnceWith({
    type: "sync-folder",
    accountId: "a",
    folderId: folder.id,
  });
  await act(async () =>
    root.render(
      <SyncProgress job={{ ...job, status: "completed", uploadedCount: 2 }} />,
    ),
  );
  expect(host.querySelector("button")).toBeNull();
  expect(api.pendingAccounts).not.toHaveBeenCalled();
});
