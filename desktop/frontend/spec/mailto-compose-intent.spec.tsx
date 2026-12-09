import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useComposeStore } from "../src/state/useComposeStore";
import { useMailtoIntentQueue } from "../src/state/useMailtoIntentQueue";
import type { EmailAccount } from "../src/types/account";
import type { ComposeDraftState } from "../src/types/settings";
import type { OverlayModal, WorkspaceScreen } from "../src/types/ui";

const composeMocks = vi.hoisted(() => ({
  createDraft: vi.fn(),
  saveDraft: vi.fn(),
  getDraft: vi.fn(),
  deleteDraft: vi.fn(),
}));

vi.mock("../src/state/storageHelpers", async (importOriginal) => {
  const actual =
    await importOriginal<typeof import("../src/state/storageHelpers")>();
  return { ...actual, isWailsDesktop: () => true };
});

vi.mock("../src/services/backendClient", () => ({
  composeApi: composeMocks,
  parseBackendError: (err: unknown) => {
    const raw = err instanceof Error ? err.message : String(err);
    if (raw.includes("ERR_PIN_REQUIRED"))
      return { code: "ERR_PIN_REQUIRED", message: raw };
    if (raw.includes("尚未添加任何邮箱"))
      return { code: "ERR_INVALID_INPUT", message: raw };
    return { code: "ERR_INTERNAL", message: raw };
  },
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
    ...{
      id: "draft-1",
      mode: "new" as const,
      minimized: false,
      accountId: "acc-1",
    },
    ...{ lockedAccount: false, to: [], cc: [], bcc: [], showCcBcc: false },
    ...{ subject: "", body: "", attachments: [], savedAt: "16:00" },
    ...patch,
  };
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

describe("桌面端 mailto 原子创建与状态边界", () => {
  it("一次性原子传递 to/cc/bcc/subject/body，并在替换未保存草稿前自动落库", async () => {
    let store!: ReturnType<typeof useComposeStore>;
    function Harness() {
      store = useComposeStore([sampleAccount], "acc-1", "prof:none");
      return null;
    }
    act(() => root.render(<Harness />));

    composeMocks.createDraft.mockResolvedValueOnce(
      makeDraft({ id: "draft-old", subject: "旧草稿" }),
    );
    await act(async () => {
      await store.openPrefilledCompose({ subject: "旧草稿" });
    });
    act(() => store.updateDraft({ body: "刚输入尚未满2秒防抖的内容" }));

    composeMocks.saveDraft.mockImplementation(
      async (d: ComposeDraftState) => d,
    );
    composeMocks.createDraft.mockImplementationOnce(async (req) =>
      makeDraft({
        id: "draft-mailto",
        to: req.prefillTo ?? [],
        cc: req.prefillCc ?? [],
        bcc: req.prefillBcc ?? [],
        showCcBcc: true,
        subject: req.subject ?? "",
        body: `${req.body ?? ""}\n\n-- \nSignature`,
      }),
    );

    let res!: Awaited<ReturnType<typeof store.openPrefilledCompose>>;
    await act(async () => {
      res = await store.openPrefilledCompose({
        to: ["hello@suyoua.com"],
        cc: ["cc@suyoua.com"],
        bcc: ["bcc@suyoua.com"],
        subject: "来自 Safari 的反馈",
        body: "你好，这是正文",
      });
    });
    expect(composeMocks.saveDraft.mock.calls[0]?.[0]?.id).toBe("draft-old");
    expect(res).toEqual({ status: "opened", replacedExisting: true });
    expect(store.draft).toMatchObject({
      to: ["hello@suyoua.com"],
      cc: ["cc@suyoua.com"],
      bcc: ["bcc@suyoua.com"],
      subject: "来自 Safari 的反馈",
    });
    expect(store.draft?.body).toContain("你好，这是正文");
  });

  it("PIN 锁屏与零邮箱时挂起意图并给出引导，就绪后自动弹出写信窗且保留当前页面", async () => {
    const openPrefilled = vi
      .fn()
      .mockResolvedValue({ status: "opened", replacedExisting: false });
    const setOverlay = vi.fn();
    const setScreen = vi.fn();
    const pushToast = vi.fn();
    let enqueue!: (p?: { to?: string[]; subject?: string }) => void;
    function QueueHarness(p: {
      locked: boolean;
      accounts: EmailAccount[];
      overlay: OverlayModal;
      screen?: WorkspaceScreen;
    }) {
      enqueue = useMailtoIntentQueue({
        ready: true,
        hydrating: false,
        screen: p.screen ?? "calendar",
        setScreen,
        activeProfileId: "personal",
        activeProfileLocked: p.locked,
        accounts: p.accounts,
        overlay: p.overlay,
        setOverlay,
        openPrefilledCompose: openPrefilled,
        pushToast,
      }).enqueue;
      return null;
    }

    act(() =>
      root.render(
        <QueueHarness locked={true} accounts={[]} overlay={{ type: "none" }} />,
      ),
    );
    act(() => enqueue({ to: ["hello@suyoua.com"], subject: "Safari" }));
    expect(openPrefilled).not.toHaveBeenCalled();
    expect(setOverlay).toHaveBeenCalledWith({
      type: "profile-manage",
      mode: "unlock",
      targetProfileId: "personal",
    });

    act(() =>
      root.render(
        <QueueHarness
          locked={false}
          accounts={[]}
          overlay={{ type: "none" }}
        />,
      ),
    );
    expect(pushToast).toHaveBeenCalledTimes(1);
    expect(setOverlay).toHaveBeenLastCalledWith({ type: "add-account" });
    expect(openPrefilled).not.toHaveBeenCalled();

    await act(async () =>
      root.render(
        <QueueHarness
          locked={false}
          accounts={[sampleAccount]}
          overlay={{ type: "settings", tab: "general" }}
          screen="calendar"
        />,
      ),
    );
    expect(openPrefilled).toHaveBeenCalledExactlyOnceWith({
      to: ["hello@suyoua.com"],
      subject: "Safari",
    });
    expect(setScreen).not.toHaveBeenCalled();
    expect(setOverlay).toHaveBeenLastCalledWith({ type: "none" });
  });
});
