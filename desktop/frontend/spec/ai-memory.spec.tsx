import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { MailChatHistory } from "../src/components/ai/reader/MailChatHistory";
import { MailMemoryPanel } from "../src/components/ai/reader/MailMemoryPanel";
import { AiPersonalMemory } from "../src/components/settings/ai/AiPersonalMemory";
import {
  installResizeObserverStub,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { AiChatTurn } from "../src/types/workspace";

const Context = createContext<unknown>(null);
const api = vi.hoisted(() => ({
  updateAppSettings: vi.fn(),
  previewChatMemory: vi.fn(),
  readChatArchive: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(Context),
}));
vi.mock("../src/services/backendClient", () => ({
  profileApi: api,
  aiApi: api,
}));

const pair = (id: string): AiChatTurn[] => [
  { id: id + "-q", role: "user", content: id + "提问", timestamp: "" },
  { id: id + "-a", role: "assistant", content: id + "回答", timestamp: "" },
];
const clearChat = vi.fn();
const close = vi.fn();
const toast = vi.fn();
const latest = pair("最近");
function Harness({ question = "价格" }: { question?: string }) {
  const [settings, setSettings] = useState({
    ...INITIAL_SETTINGS,
    aiPersonalMemory: "简短回复",
  });
  const value = {
    workspace: {
      activeProfileId: "work",
      settings,
      applySettingsFromBackend: (patch: object) =>
        setSettings((s) => ({ ...s, ...patch })),
    },
    toastStore: { pushToast: toast },
    aiStore: {
      result: { status: "idle" },
      isSensitiveOverridden: () => false,
      getChats: () => latest,
      history: { archived: { mail: 2 }, clearChat },
    },
  };
  return (
    <Context.Provider value={value}>
      <AiPersonalMemory />
      <MailChatHistory
        mailId="mail"
        chats={latest}
        anchorBeforePrepend={() => undefined}
      />
      <MailMemoryPanel mailId="mail" question={question} onClose={close} />
    </Context.Provider>
  );
}
let root: Root;
const button = (text: string) =>
  Array.from(document.querySelectorAll("button")).find((item) =>
    item.textContent?.includes(text),
  )!;
const click = (text: string) => act(async () => button(text).click());
beforeEach(async () => {
  vi.useFakeTimers();
  vi.clearAllMocks();
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  api.previewChatMemory.mockResolvedValue({
    recent: latest,
    highlights: ["确认交期"],
    related: pair("价格"),
    summary: "打样费用在大货结算时抵扣。",
    through: 6,
    lastRecall: pair("样品费"),
    total: 18,
  });
  root = createRoot(document.getElementById("mount")!);
  await act(async () => root.render(<Harness />));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("保存失败保留编辑，重试后可清空记忆", async () => {
  const field = document.querySelector("textarea")!;
  api.updateAppSettings
    .mockRejectedValueOnce(new Error())
    .mockImplementation(async (_profileId: string, patch: object) => patch);
  await act(async () => setNativeInputValue(field, "  先说结论 "));
  await click("保存");
  expect(field.value).toBe("  先说结论 ");
  expect(toast).toHaveBeenCalledWith(
    expect.objectContaining({ tone: "warning" }),
  );
  await click("保存");
  expect(field.value).toBe("先说结论");
  await click("清空");
  await click("保存");
  expect(api.updateAppSettings).toHaveBeenLastCalledWith("work", {
    aiPersonalMemory: "",
  });
  expect(button("保存").disabled).toBe(true);
});

it("预览当前问题的记忆，可翻两页旧问答并确认清空", async () => {
  await act(async () => vi.advanceTimersByTime(250));
  expect(api.previewChatMemory).toHaveBeenCalledWith("mail", "价格", false);
  expect(document.body.textContent).toContain("确认交期");
  expect(document.body.textContent).toContain("价格回答");
  expect(document.body.textContent).toContain("Omni AI 自动总结 · 前 6 轮");
  expect(document.body.textContent).toContain("打样费用在大货结算时抵扣。");
  expect(document.body.textContent).toContain("样品费回答");
  expect(document.body.textContent).toContain("输入时仅本地预览");
  api.readChatArchive
    .mockResolvedValueOnce({ turns: pair("中间"), before: 11 })
    .mockResolvedValueOnce({ turns: pair("最早"), before: 0 });
  await click("查看更早");
  await click("查看更早");
  expect(api.readChatArchive).toHaveBeenLastCalledWith("mail", 11, false);
  expect(
    Array.from(
      document.querySelectorAll(".ai-chat-bubble.user"),
      (el) => el.textContent,
    ),
  ).toEqual(["最早提问", "中间提问", "最近提问"]);
  await click("清空此邮件的问答");
  await click("取消");
  expect(clearChat).not.toHaveBeenCalled();
  await click("清空此邮件的问答");
  await click("删除");
  expect(clearChat).toHaveBeenCalledWith("mail");
  expect(close).toHaveBeenCalledOnce();
});

it("展示用户原话的更新来源，切换提问时立即移除旧预览", async () => {
  api.previewChatMemory.mockResolvedValueOnce({
    recent: latest,
    total: 14,
    localOnly: true,
    notes: [
      { turn: 8, kind: "decision", quote: "改到下周一确认", replaces: 2 },
    ],
  });
  await act(async () => root.render(<Harness question="时间" />));
  await act(async () => vi.advanceTimersByTime(250));
  expect(document.body.textContent).toContain("改到下周一确认");
  expect(document.body.textContent).toContain("第 8 轮更新了第 2 轮的内容");
  expect(document.body.textContent).toContain("上次整理未完成");
  await act(async () => root.render(<Harness question="预算" />));
  expect(document.body.textContent).not.toContain("改到下周一确认");
});
