import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { AgentSessionPopover } from "../src/components/ai/AgentSessionPopover";
import { setNativeInputValue } from "../src/components/ai/agentCopilotTestFixture";
import { setCurrentLanguage } from "../src/i18n";
import type { AgentSession } from "../src/types/agent";

const api = vi.hoisted(() => ({ history: vi.fn() }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  GetCodexHistory: api.history,
}));
let root: Root;
let host: HTMLDivElement;
const sessions: AgentSession[] = [
  {
    id: "one",
    engine: "codex",
    title: "今日未读",
    remoteSessionId: "r1",
    kbDir: "",
    createdAt: 1,
    updatedAt: Date.now(),
  },
  {
    id: "two",
    engine: "codex",
    title: "报价回复",
    remoteSessionId: "r2",
    kbDir: "",
    createdAt: 1,
    updatedAt: Date.now() - 86400000,
  },
  {
    id: "old",
    engine: "codex",
    title: "归档会话",
    remoteSessionId: "r3",
    kbDir: "",
    createdAt: 1,
    updatedAt: 1,
    archived: true,
  },
];
const select = vi.fn();
const manage = vi.fn();
function button(label: string, scope: ParentNode = document.body) {
  const node = [...scope.querySelectorAll<HTMLButtonElement>("button")].find(
    (el) =>
      el.textContent?.trim() === label ||
      el.getAttribute("aria-label") === label,
  );
  if (!node) throw Error("Missing button " + label);
  return node;
}
const popup = () =>
  document.querySelector<HTMLElement>(".agent-session-popover")!;
async function open() {
  await act(async () => button("切换历史会话").click());
}
async function more(title: string) {
  await act(async () => button(title + " 的操作").click());
}
beforeEach(async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  vi.clearAllMocks();
  manage.mockResolvedValue(true);
  api.history.mockResolvedValue({
    entries: [{ id: "entry", role: "assistant", text: "原始记录" }],
    nextCursor: "",
  });
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
  await act(async () =>
    root.render(
      <AgentSessionPopover
        sessions={sessions}
        activeSessionId="one"
        onSelectSession={select}
        manageSession={manage}
      />,
    ),
  );
  await open();
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
});

it("按日期分组、搜索标题并直接打开匹配会话", async () => {
  expect(popup().querySelector('[aria-label="今天"]')).not.toBeNull();
  expect(popup().querySelector('[aria-label="昨天"]')).not.toBeNull();
  expect(popup().textContent).not.toContain("新会话");
  const search = popup().querySelector<HTMLInputElement>(
    ".agent-session-search",
  )!;
  await act(async () => setNativeInputValue(search, "报价"));
  expect(popup().querySelectorAll(".agent-session-row")).toHaveLength(1);
  await act(async () => button("报价回复", popup()).click());
  expect(select).toHaveBeenCalledWith("two");
  expect(popup()).toBeNull();
});

it("更多菜单属于对应行，重命名后返回列表并保留活动会话", async () => {
  await more("报价回复");
  await act(async () => button("重命名").click());
  const input = popup().querySelector<HTMLInputElement>(
    'input[aria-label="重命名"]',
  )!;
  expect(input.value).toBe("报价回复");
  await act(async () => setNativeInputValue(input, "更新后的报价"));
  await act(async () => button("保存").click());
  expect(manage).toHaveBeenLastCalledWith(
    sessions[1],
    "rename",
    "更新后的报价",
  );
  expect(select).not.toHaveBeenCalled();
  expect(popup().querySelector(".agent-session-list")).not.toBeNull();
});

it("归档和恢复有明确入口，归档标题本身不会恢复", async () => {
  await more("报价回复");
  await act(async () =>
    button("归档", document.querySelector('[role="menu"]')!).click(),
  );
  expect(manage).toHaveBeenLastCalledWith(sessions[1], "archive", "");
  await act(async () => button("已归档", popup()).click());
  expect(popup().querySelector(".agent-session-item")).toBeNull();
  await act(async () => button("恢复 · 归档会话").click());
  expect(manage).toHaveBeenLastCalledWith(sessions[2], "restore", "");
  expect(popup()).toBeNull();
});

it("删除前展示对应标题并允许取消，确认后删除指定记录", async () => {
  await more("报价回复");
  await act(async () => button("删除本地记录").click());
  expect(
    popup().querySelector(".agent-session-edit-subject")?.textContent,
  ).toBe("报价回复");
  expect(document.activeElement?.textContent).toBe("取消");
  await act(async () => button("取消").click());
  expect(manage).not.toHaveBeenCalled();
  await more("报价回复");
  await act(async () => button("删除本地记录").click());
  await act(async () => button("删除本地记录", popup()).click());
  expect(manage).toHaveBeenLastCalledWith(sessions[1], "delete", "");
});

it("从非当前会话打开对应的原始记录", async () => {
  await more("报价回复");
  await act(async () => button("原始会话记录").click());
  expect(api.history).toHaveBeenCalledWith("two", "");
  expect(popup().textContent).toContain("原始记录");
  await act(async () => button("返回").click());
  expect(popup().querySelector(".agent-session-list")).not.toBeNull();
});
