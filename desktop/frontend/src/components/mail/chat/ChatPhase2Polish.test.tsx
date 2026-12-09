import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../../i18n";
import { ChatViewProvider } from "../../../state/ChatViewContext";
import { ChatWorkspaceView } from "./ChatWorkspaceView";
import {
  buildPhase2MockMails,
  PHASE2_WORKSPACE,
} from "./chatPhase2TestFixture";

const sendMailWithUndo = vi.hoisted(() => vi.fn());
const permanentDelete = vi.hoisted(() => vi.fn());
const updateMail = vi.hoisted(() => vi.fn());
const markRead = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));

const MOCK_APP = {
  viewport: "wide" as const,
  triggerSyncAll: vi.fn(),
  requestAiAction: vi.fn(),
  sendMailWithUndo,
  toastStore: { pushToast: vi.fn() },
  composeStore: { openNewCompose: vi.fn(), updateDraft: vi.fn() },
  mailStore: {
    searchQuery: "",
    activeAccountId: null,
    activeFolder: "inbox" as const,
    activeLabelId: null,
    markRead,
    openMail: vi.fn(),
    permanentDelete,
    updateMail,
    mails: buildPhase2MockMails(),
  },
  workspace: {
    ...PHASE2_WORKSPACE,
    setOverlay: vi.fn(),
    setContacts: vi.fn(),
  },
};

vi.mock("../../../state/AppContext", () => ({
  useApp: () => MOCK_APP,
}));

let root: Root;

beforeEach(() => {
  sendMailWithUndo.mockReset();
  permanentDelete.mockReset();
  updateMail.mockReset();
  MOCK_APP.mailStore.mails = buildPhase2MockMails();
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.setItem(
    "omnimail.chat.prefs.v1",
    JSON.stringify({
      defaultViewMode: "chat",
      stripQuotesEnabled: true,
      vipPinBoost: true,
      profileSidebarOpen: false,
    }),
  );
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("支持气泡一键双语对照、撤回重改、失败一键重发与胶囊框直传附件定时发送", async () => {
  await act(async () => {
    root.render(
      <ChatViewProvider>
        <ChatWorkspaceView />
      </ChatViewProvider>,
    );
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 20));
  });

  const trBtn = Array.from(document.querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === "译",
  );
  expect(trBtn).not.toBeUndefined();
  await act(async () => {
    trBtn!.click();
  });
  expect(
    document.querySelector(".chat-bubble-bilingual-line")?.textContent,
  ).toContain("【译文】Please review");

  const retryBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("一键重发"),
  );
  expect(retryBtn).not.toBeUndefined();
  await act(async () => {
    retryBtn!.click();
  });
  expect(updateMail).toHaveBeenCalledWith("mail-out-fail", {
    outboxError: undefined,
    statusBadge: undefined,
  });

  const recallBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("撤回 ("),
  );
  expect(recallBtn).not.toBeUndefined();
  await act(async () => {
    recallBtn!.click();
  });
  expect(permanentDelete).toHaveBeenCalledWith(["mail-out-undo"]);
  const textarea = document.querySelector<HTMLTextAreaElement>(
    ".chat-composer-textarea",
  );
  expect(textarea?.value).toBe("Got it, checking right now.");

  const aiBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("AI 润色"),
  );
  await act(async () => {
    aiBtn!.click();
  });
  expect(document.querySelector(".chat-inline-ai-card")).not.toBeNull();
  const replaceBtn = Array.from(document.querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === "替换草稿",
  );
  expect(replaceBtn).not.toBeUndefined();
  await act(async () => {
    replaceBtn!.click();
  });

  const fileInput = document.querySelector<HTMLInputElement>(
    '.chat-composer-shell input[type="file"]',
  );
  const mockFile = new File(["pdf-bytes"], "tokens-spec.pdf", {
    type: "application/pdf",
  });
  Object.defineProperty(fileInput!, "files", {
    value: [mockFile],
    configurable: true,
  });
  await act(async () => {
    fileInput!.dispatchEvent(new Event("change", { bubbles: true }));
    await new Promise((r) => setTimeout(r, 15));
  });
  expect(document.body.textContent).toContain("tokens-spec.pdf");

  const schedBtn = document.querySelector<HTMLButtonElement>(
    'button[aria-label="定时发送"]',
  );
  await act(async () => {
    schedBtn!.click();
  });
  await act(async () => {
    document
      .querySelector<HTMLButtonElement>(".chat-schedule-preset-btn")!
      .click();
  });
  expect(document.querySelector(".chat-capsule-sched-chip")).not.toBeNull();

  await act(async () => {
    document.querySelector<HTMLButtonElement>(".chat-send-btn")!.click();
  });
  expect(sendMailWithUndo).toHaveBeenCalledTimes(1);
  const sentPayload = sendMailWithUndo.mock.calls[0][0];
  expect(sentPayload.scheduledAt).toBeTruthy();
  expect(sentPayload.attachments?.[0]?.name).toBe("tokens-spec.pdf");
});
