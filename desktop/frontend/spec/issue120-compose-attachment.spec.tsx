import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { extractClipboardFiles } from "../src/components/compose/editor/composeExtensions";
import { useComposeDropZone } from "../src/components/compose/useComposeDropZone";
import {
  DESKTOP_FILES_DROPPED_EVENT,
  WAILS_DROP_ACTIVE_CLASS,
  type DesktopFilesDroppedEvent,
} from "../src/services/fileDropEvents";
import { useComposeStore } from "../src/state/useComposeStore";
import type { EmailAccount } from "../src/types/account";

const wailsListeners = vi.hoisted(
  () => new Map<string, (ev: { data: unknown }) => void>(),
);
const mediaMocks = vi.hoisted(() => ({
  saveDraftInlineImageFromPath: vi.fn(),
}));
const composeMocks = vi.hoisted(() => ({
  createDraft: vi.fn(),
  saveDraft: vi.fn(),
  deleteDraft: vi.fn(),
}));

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, cb: (ev: { data: unknown }) => void) => {
      wailsListeners.set(name, cb);
      return () => wailsListeners.delete(name);
    },
  },
}));
vi.mock("../src/state/storageHelpers", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => true,
}));
vi.mock("../src/services/backendClient", () => ({
  composeApi: composeMocks,
  parseBackendError: (e: unknown) => ({ code: "ERR", message: String(e) }),
}));
vi.mock("../src/services/composeMediaApi", async (importOriginal) => {
  const actual =
    await importOriginal<typeof import("../src/services/composeMediaApi")>();
  return {
    ...actual,
    composeMediaApi: { ...actual.composeMediaApi, ...mediaMocks },
  };
});

const account: EmailAccount = {
  ...{
    id: "acc-1",
    provider: "gmail",
    name: "Personal",
    email: "me@example.com",
  },
  ...{ status: "connected", unreadCount: 0, lastSyncedAt: "刚刚" },
};

interface Snap {
  dragging: boolean;
  shiftInline: boolean;
  attachments: Array<{ name: string; filePath?: string }>;
}

function TestHarness({ onSnap }: { onSnap: (s: Snap) => void }) {
  const store = useComposeStore([account], "acc-1", "inbox");
  const drop = useComposeDropZone({
    draft: store.draft,
    appendAttachments: store.appendDraftAttachments,
    pushToast: vi.fn(),
    onInsertInlineImage: vi.fn(),
  });
  onSnap({
    dragging: drop.dragging,
    shiftInline: drop.shiftInline,
    attachments: store.draft?.attachments ?? [],
  });
  return (
    <div>
      <button
        type="button"
        data-testid="open"
        onClick={() => void store.openPrefilledCompose({ subject: "测试" })}
      />
      <button
        type="button"
        data-testid="append2"
        onClick={() => {
          const id = store.draft?.id;
          const mk = (k: string, name: string) => [
            { id: k, name, sizeText: "1 KB", status: "ready" as const },
          ];
          store.appendDraftAttachments(mk("1", "a.pdf"), id);
          store.appendDraftAttachments(mk("2", "b.mp4"), id);
        }}
      />
      <div data-testid="card" {...drop.dropZoneProps} />
    </div>
  );
}

describe("Issue #120 写信附件拖拽、粘贴与并发追加闭环", () => {
  let root: Root;
  let host: HTMLDivElement;

  beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    vi.clearAllMocks();
    wailsListeners.clear();
    composeMocks.createDraft.mockResolvedValue({
      ...{ id: "draft-120", mode: "new", minimized: false, accountId: "acc-1" },
      ...{ lockedAccount: false, to: [], cc: [], bcc: [], showCcBcc: false },
      ...{ subject: "测试", body: "", attachments: [], savedAt: "16:00" },
    });
    composeMocks.saveDraft.mockImplementation(async (d) => d);
    mediaMocks.saveDraftInlineImageFromPath.mockResolvedValue({
      ...{ attachmentId: "dimg-120", contentId: "cid-120@omnimail.local" },
      ...{ url: "/omnimail-cid/dimg-120", filename: "diagram.png" },
      ...{ mimeType: "image/png", sizeBytes: 4096 },
    });
    host = document.body.appendChild(document.createElement("div"));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it("支持 Wails 原生文件拖放、Shift 内嵌图片及连续追加附件不丢失", async () => {
    let latest: Snap = { dragging: false, shiftInline: false, attachments: [] };
    act(() => root.render(<TestHarness onSnap={(s) => (latest = s)} />));
    await act(async () => {
      host.querySelector<HTMLButtonElement>('[data-testid="open"]')?.click();
    });

    const card = host.querySelector<HTMLDivElement>('[data-testid="card"]');
    expect(card?.getAttribute("data-file-drop-target")).toBe("compose");

    await act(async () => {
      card?.classList.add(WAILS_DROP_ACTIVE_CLASS);
      window.__omnimailSyncNativeDrag?.(200, 160, true, true);
    });
    expect(latest.dragging).toBe(true);
    expect(latest.shiftInline).toBe(true);

    const emitDrop = wailsListeners.get(DESKTOP_FILES_DROPPED_EVENT);
    const makeDropped = (path: string, name: string, mimeType: string) => ({
      path,
      name,
      sizeBytes: 100,
      sizeText: "100 B",
      mimeType,
    });
    const sendDrop = (
      shiftKey: boolean,
      file: ReturnType<typeof makeDropped>,
    ) =>
      emitDrop?.({
        data: {
          target: "compose",
          shiftKey,
          files: [file],
        } satisfies DesktopFilesDroppedEvent,
      });
    await act(async () => {
      sendDrop(false, makeDropped("C:\\a.mp4", "a.mp4", "video/mp4"));
      sendDrop(true, makeDropped("C:\\b.png", "b.png", "image/png"));
    });

    expect(mediaMocks.saveDraftInlineImageFromPath).toHaveBeenCalledWith(
      "draft-120",
      "C:\\b.png",
    );
    act(() =>
      host.querySelector<HTMLButtonElement>('[data-testid="append2"]')?.click(),
    );
    expect(latest.attachments.map((a) => a.name)).toEqual([
      "a.mp4",
      "a.pdf",
      "b.mp4",
    ]);
  });

  it("extractClipboardFiles 区分粘贴图片与普通文件附件", () => {
    const png = new File(["img"], "shot.png", { type: "image/png" });
    const mp4 = new File(["vid"], "demo.mp4", { type: "video/mp4" });
    const parsed = extractClipboardFiles({
      items: [],
      files: [png, mp4],
    } as unknown as DataTransfer);
    expect(parsed.images.map((f) => f.name)).toEqual(["shot.png"]);
    expect(parsed.attachments.map((f) => f.name)).toEqual(["demo.mp4"]);
  });
});
