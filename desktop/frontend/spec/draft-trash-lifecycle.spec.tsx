import { act, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { MoveFolderModal } from "../src/components/overlays/MoveFolderModal";
import { setCurrentLanguage } from "../src/i18n";
import { useComposeStore } from "../src/state/useComposeStore";
import { useMailMutations } from "../src/state/useMailMutations";
import type { EmailAccount } from "../src/types/account";
import type { FolderId, MailItem } from "../src/types/mail";
import type { ComposeDraftState } from "../src/types/settings";

const mocks = vi.hoisted(() => ({
  createDraft: vi.fn(),
  saveDraft: vi.fn(),
  getDraft: vi.fn(),
  deleteDraft: vi.fn(),
  moveToFolder: vi.fn().mockResolvedValue(undefined),
  deletePermanently: vi.fn().mockResolvedValue(undefined),
  emptyTrash: vi.fn().mockResolvedValue(undefined),
  setOverlay: vi.fn(),
  pushToast: vi.fn(),
  appMoveMails: vi.fn(),
}));

vi.mock("../src/state/storageHelpers", async (importOriginal) => {
  const actual =
    await importOriginal<typeof import("../src/state/storageHelpers")>();
  return { ...actual, isWailsDesktop: () => true };
});

vi.mock("../src/services/backendClient", () => ({
  composeApi: {
    createDraft: mocks.createDraft,
    saveDraft: mocks.saveDraft,
    getDraft: mocks.getDraft,
    deleteDraft: mocks.deleteDraft,
  },
  mailApi: {
    moveToFolder: mocks.moveToFolder,
    deletePermanently: mocks.deletePermanently,
    emptyTrash: mocks.emptyTrash,
  },
  parseBackendError: (err: unknown) => ({
    code: "ERR_INTERNAL",
    message: String(err),
  }),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { setOverlay: mocks.setOverlay, accounts: [], folders: [] },
    mailStore: { mails: [], moveToFolder: mocks.appMoveMails },
    toastStore: { pushToast: mocks.pushToast },
  }),
}));

const sampleAccount: EmailAccount = {
  id: "acc-1",
  provider: "gmail",
  name: "Personal",
  email: "me@example.com",
  status: "connected",
  unreadCount: 0,
  lastSyncedAt: "刚刚",
};

function makeDraft(patch: Partial<ComposeDraftState> = {}): ComposeDraftState {
  return {
    ...{ id: "draft-118", mode: "new" as const, minimized: true },
    ...{ accountId: "acc-1", lockedAccount: false, showCcBcc: false },
    ...{ to: ["peer@example.com"], cc: [], bcc: [], attachments: [] },
    ...{ subject: "待移入回收站草稿", body: "初始草稿正文", savedAt: "16:00" },
    ...patch,
  };
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  setCurrentLanguage("zh");
  vi.useFakeTimers();
  vi.clearAllMocks();
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  vi.useRealTimers();
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

describe("草稿移至回收站与恢复的前端状态一致性 (#118)", () => {
  it("将活跃/最小化草稿移至回收站时立即关闭写信态并取消待触发自动保存，避免回写草稿箱", async () => {
    const refreshCounts = vi.fn().mockResolvedValue(undefined);
    let compose!: ReturnType<typeof useComposeStore>;
    let mutations!: ReturnType<typeof useMailMutations>;

    function Harness({ folder }: { folder: FolderId }) {
      const [mails, setMails] = useState<MailItem[]>([
        { id: "draftmsg-draft-118", folder: "drafts" } as MailItem,
      ]);
      const [, setChecked] = useState<string[]>([]);
      const [, setSelected] = useState("");
      compose = useComposeStore([sampleAccount], "acc-1", "prof:none");
      mutations = useMailMutations(
        mails,
        setMails,
        setChecked,
        setSelected,
        folder,
        refreshCounts,
        () => undefined,
      );
      return null;
    }

    act(() => root.render(<Harness folder="drafts" />));
    mocks.createDraft.mockResolvedValueOnce(makeDraft());
    await act(async () => {
      await compose.openPrefilledCompose({ subject: "待移入回收站草稿" });
    });
    expect(compose.draft?.id).toBe("draft-118");

    // 模拟用户刚编辑内容触发 2s 防抖自动保存定时器，随即在列表将该草稿移入回收站
    act(() => compose.updateDraft({ body: "刚修改尚未落库的文本" }));
    act(() => mutations.moveMails(["draftmsg-draft-118"], "trash"));

    expect(compose.draft).toBeNull();
    await act(async () => {
      vi.advanceTimersByTime(2500);
    });
    expect(mocks.saveDraft).not.toHaveBeenCalled();
    expect(mocks.moveToFolder).toHaveBeenCalledWith(
      ["draftmsg-draft-118"],
      "trash",
    );
    expect(refreshCounts).toHaveBeenCalledTimes(1);
  });

  it("discardDraft 等待后端 DeleteDraft 完成后才返回，避免列表提前读取旧草稿", async () => {
    let compose!: ReturnType<typeof useComposeStore>;
    function Harness() {
      compose = useComposeStore([sampleAccount], "acc-1", "prof:none");
      return null;
    }
    act(() => root.render(<Harness />));
    mocks.createDraft.mockResolvedValueOnce(makeDraft({ minimized: false }));
    await act(async () => {
      await compose.openPrefilledCompose();
    });

    let resolveDelete!: () => void;
    mocks.deleteDraft.mockImplementationOnce(
      () => new Promise<void>((r) => (resolveDelete = r)),
    );
    let settled = false;
    let pending!: Promise<void>;
    act(() => {
      pending = compose.discardDraft().then(() => {
        settled = true;
      });
    });
    expect(compose.draft).toBeNull();
    expect(settled).toBe(false);
    await act(async () => {
      resolveDelete();
      await pending;
    });
    expect(settled).toBe(true);
  });

  it("MoveFolderModal 对本地草稿提供「草稿箱」恢复目标，普通邮件不显示草稿箱", () => {
    act(() =>
      root.render(<MoveFolderModal mailIds={["draftmsg-draft-118"]} />),
    );
    const draftButtons = Array.from(
      document.querySelectorAll("button.filing-choice"),
    ).map((b) => b.textContent ?? "");
    expect(draftButtons.some((txt) => txt.includes("草稿箱"))).toBe(true);

    act(() => root.render(<MoveFolderModal mailIds={["msg-inbox-1"]} />));
    const regularButtons = Array.from(
      document.querySelectorAll("button.filing-choice"),
    ).map((b) => b.textContent ?? "");
    expect(regularButtons.some((txt) => txt.includes("草稿箱"))).toBe(false);
  });
});
