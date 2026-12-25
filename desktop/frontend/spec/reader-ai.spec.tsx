import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ReaderAi } from "../src/components/ai/reader/ReaderAi";
import {
  installResizeObserverStub,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { INITIAL_MAILS } from "../src/data/mails";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useAiStore } from "../src/state/useAiStore";
import { useAppActions } from "../src/state/useAppActions";

const TestCtx = createContext<unknown>(null);
const mocks = vi.hoisted(() => ({
  ask: vi.fn().mockResolvedValue("ok"),
  summary: vi.fn().mockResolvedValue({
    summary: "当前邮件摘要",
    deadlines: [],
    draftReply: "",
  }),
  draft: vi.fn(),
  cancel: vi.fn().mockResolvedValue(undefined),
  cache: vi.fn().mockResolvedValue({ turns: [], insight: null }),
  listeners: new Map<string, (event: { data: unknown }) => void>(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/services/backendClient", () => ({
  aiApi: {
    askMailStream: mocks.ask,
    summarizeMail: mocks.summary,
    generateReplyDraft: mocks.draft,
    getCachedInsight: mocks.cache,
    cancelRequest: mocks.cancel,
  },
  parseBackendError: (err: Error) => ({ code: "", message: err.message }),
}));
vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, fn: (event: { data: unknown }) => void) => {
      mocks.listeners.set(name, fn);
      return () => mocks.listeners.delete(name);
    },
  },
}));
vi.mock("../src/components/mail/translation/TranslationContext", () => ({
  useTranslation: () => ({ language: "zh-CN", confirmedSource: "auto" }),
}));

function Harness({ index = 0 }: { index?: number }) {
  const aiStore = useAiStore();
  const selectedMail = INITIAL_MAILS[index];
  const [follow, setFollow] = useState(false);
  const workspace = {
    activeProfileId: "work",
    screen: "mail",
    settings: {
      ...INITIAL_SETTINGS,
      aiEnabled: true,
      aiRequireConfirmEachTime: false,
      aiAutoSummarizeOnOpen: true,
    },
    setLeftNavOpen: vi.fn(),
    overlay: { type: "none" },
  };
  const mailStore = { selectedMail, explicitlyOpened: true };
  const { requestAiAction } = useAppActions(
    workspace as Parameters<typeof useAppActions>[0],
    mailStore as Parameters<typeof useAppActions>[1],
    aiStore,
    {} as Parameters<typeof useAppActions>[3],
  );
  return (
    <TestCtx.Provider
      value={{
        workspace,
        mailStore,
        composeStore: { quickReplyText: "" },
        aiStore,
        requestAiAction,
      }}
    >
      <div data-sidebar={aiStore.aiOpen} />
      <ReaderAi
        key={selectedMail.id}
        mail={selectedMail}
        layer={document.body}
        followSummary={follow}
        onFollowSummary={setFollow}
      />
    </TestCtx.Provider>
  );
}
let root: Root;
const el = (selector: string) =>
  document.querySelector<HTMLButtonElement>(selector)!;
const click = async (selector: string) => act(async () => el(selector).click());
beforeEach(async () => {
  installResizeObserverStub();
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(el("#mount"));
  await act(async () => root.render(<Harness />));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("正文分析独立返回，问答浮窗仅显示本封问答，切信取消正在生成的回答", async () => {
  await click(".reader-ai-more");
  await click('[role="menuitem"]');
  expect(mocks.draft).not.toHaveBeenCalled();
  expect(mocks.ask).toHaveBeenCalledWith(
    expect.objectContaining({
      mailId: INITIAL_MAILS[0].id,
      analysisOnly: true,
    }),
  );
  const { requestId, mailId } = mocks.ask.mock.calls[0][0];
  await act(async () =>
    mocks.listeners.get("omnimail:ai:done")!({
      data: { requestId, mailId, fullText: "核对日程" },
    }),
  );
  expect(el(".reader-ai-result").textContent).toContain("核对日程");
  await click(".reader-ai-ask button");
  expect(el(".mail-question").textContent).not.toContain("核对日程");
  const input = document.querySelector<HTMLTextAreaElement>(
    ".mail-question-text",
  )!;
  await act(async () => setNativeInputValue(input, "时间呢？"));
  await click(".mail-question-send");
  expect(mocks.ask).toHaveBeenLastCalledWith(
    expect.objectContaining({
      mailId,
      question: "时间呢？",
      analysisOnly: false,
    }),
  );
  expect(el("[data-sidebar]").dataset.sidebar).toBe("false");
  await act(async () => root.render(<Harness index={1} />));
  expect(mocks.cancel).toHaveBeenCalledWith(
    mocks.ask.mock.calls[1][0].requestId,
  );
  expect(el(".mail-question")).toBeNull();
  expect(el(".reader-ai-result")).toBeNull();
});

it("手动摘要后跟随切信，收起摘要后停止自动调用", async () => {
  vi.useFakeTimers();
  await act(async () => vi.advanceTimersByTime(400));
  expect(mocks.summary).not.toHaveBeenCalled();
  await click('.reader-ai-bar > button[aria-expanded="false"]');
  expect(mocks.summary).toHaveBeenCalledTimes(1);
  await act(async () => root.render(<Harness index={1} />));
  await act(async () => vi.advanceTimersByTime(299));
  expect(mocks.summary).toHaveBeenCalledTimes(1);
  await act(async () => vi.advanceTimersByTime(1));
  expect(mocks.summary).toHaveBeenCalledWith(
    INITIAL_MAILS[1].id,
    false,
    false,
    expect.objectContaining({ autoTriggered: true }),
  );
  await click('.reader-ai-bar > button[aria-expanded="true"]');
  await act(async () => root.render(<Harness index={2} />));
  await act(async () => vi.advanceTimersByTime(400));
  expect(mocks.summary).toHaveBeenCalledTimes(2);
});

it("拟回复先填方向，允许留空，再次生成和换语气使用新方向，切信清空", async () => {
  mocks.draft.mockResolvedValue({ draftReply: "新的草稿" });
  const openDraft = () =>
    click(".reader-ai-bar > .reader-ai-action + .reader-ai-action");
  await openDraft();
  expect(mocks.draft).not.toHaveBeenCalled();
  await click(".ai-draft-actions button:last-child");
  expect(mocks.draft.mock.calls[0][2].direction).toBeUndefined();
  const input = () =>
    document.querySelector<HTMLTextAreaElement>(".ai-draft-direction")!;
  await act(async () => setNativeInputValue(input(), "  改到下周一  "));
  await click(".ai-draft-actions button:last-child");
  expect(mocks.draft.mock.calls[1][2].direction).toBe("改到下周一");
  await click(".ai-draft-actions button:nth-child(2)");
  expect(mocks.draft.mock.calls[2][2]).toMatchObject({
    direction: "改到下周一",
    tone: "friendly",
  });
  await act(async () => root.render(<Harness index={1} />));
  await openDraft();
  expect(input().value).toBe("");
});
