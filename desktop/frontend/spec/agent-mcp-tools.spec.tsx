import { act, useRef, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import {
  installResizeObserverStub,
  MOCK_RUNNING_TURN_RESULT,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { AgentMcpTools } from "../src/components/ai/mcp/AgentMcpTools";
import { hasLiveMcp } from "../src/state/useAgentSubmission";

const api = vi.hoisted(() => ({
  mail: vi.fn(),
  servers: vi.fn(),
  setOverlay: vi.fn(),
}));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  ListMailMcpTools: api.mail,
  ListCodexMcpServers: api.servers,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/services/backendClient", () => ({ agentApi: {} }));
let open = true;
let activeEngine = "codex";
let ready = false;
let turnId = "";
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { setOverlay: api.setOverlay },
    aiStore: { aiOpen: open },
    agentStore: {
      activeEngine,
      mcpSessionLive: ready,
      runningTurn: turnId ? { turnId } : null,
      activeTurns: turnId
        ? [{ id: turnId, progress: { canSteer: ready } }]
        : [],
    },
  }),
}));
let root: Root;
function Prompt() {
  const input = useRef<HTMLTextAreaElement>(null);
  const [prompt, setPrompt] = useState("待办");
  return (
    <>
      <AgentMcpTools input={input} prompt={prompt} onChange={setPrompt} />
      <textarea ref={input} readOnly value={prompt} />
    </>
  );
}
const render = () => act(async () => root.render(<Prompt />));
const click = (selector: string) =>
  act(async () => document.querySelector<HTMLButtonElement>(selector)!.click());
const search = (value: string) =>
  act(async () =>
    setNativeInputValue(
      document.querySelector<HTMLInputElement>(".agent-mcp-popover input")!,
      value,
    ),
  );
const trigger = ".agent-mcp-trigger";
const menu = () => document.querySelector(".agent-mcp-popover");
const server = {
  name: "memory",
  status: "connected",
  tools: [{ name: "memory_search", title: "查找记忆" }],
};
beforeEach(async () => {
  installResizeObserverStub();
  vi.resetAllMocks();
  setCurrentLanguage("zh-CN");
  activeEngine = "codex";
  open = true;
  ready = false;
  turnId = "";
  api.mail.mockResolvedValue([
    { name: "send_draft", readOnly: false, approval: true },
    { name: "get_thread", readOnly: true, approval: false },
  ]);
  api.servers.mockResolvedValue([server, { ...server, name: "omnimail" }]);
  document.body.innerHTML = "<div id='root'></div>";
  root = createRoot(document.getElementById("root")!);
  await render();
});
afterEach(async () => {
  await act(async () => root.unmount());
});

it("按需读取工具，按标识检索并附加到已有输入，发信显示审批", async () => {
  expect(api.mail).not.toHaveBeenCalled();
  await click(trigger);
  expect(api.servers).toHaveBeenCalledWith("");
  expect(menu()?.textContent).toContain("2 个工具");
  expect(menu()?.textContent).not.toContain("本次已连接");
  await search("memory_search");
  expect(document.querySelectorAll(".agent-mcp-row")).toHaveLength(1);
  expect(menu()?.textContent).toContain("查找记忆");
  await search("申请发送");
  await click(".agent-mcp-row");
  expect(menu()?.textContent).toContain("发送需审批");
  await click(".agent-mcp-detail button");
  expect(menu()).toBeNull();
  expect(document.querySelector("textarea")?.value).toContain(
    "待办\n请使用 OmniMail/send_draft",
  );
  expect(document.activeElement).toBe(document.querySelector("textarea"));
});

it("外部目录失败时仍能浏览邮件，支持重试、键盘关闭和侧栏隐藏", async () => {
  api.servers.mockRejectedValueOnce(Error("unavailable"));
  await click(trigger);
  expect(menu()?.textContent).toContain("邮件与联系人");
  await click(".agent-mcp-note button");
  expect(menu()?.textContent).toContain("memory");
  await act(async () => {
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
  });
  expect(menu()).toBeNull();
  expect(document.activeElement).toBe(document.querySelector(trigger));
  await click(trigger);
  open = false;
  await render();
  expect(menu()).toBeNull();
});

it("运行中的 Codex 只查当前回合，其他引擎显示邮件工具", async () => {
  turnId = "t1";
  await render();
  await click(trigger);
  expect(api.servers).not.toHaveBeenCalled();
  ready = true;
  await render();
  expect(api.servers).toHaveBeenCalledWith("t1");
  expect(menu()?.textContent).toContain("本次已连接");
  await search("get_thread");
  turnId = "";
  ready = false;
  await render();
  expect(
    document.querySelector<HTMLInputElement>(".agent-mcp-popover input")?.value,
  ).toBe("get_thread");
  expect(menu()?.textContent).toContain("读取邮件对话");
  await click(trigger);
  turnId = "";
  activeEngine = "claude";
  await render();
  await click(trigger);
  expect(api.servers).toHaveBeenCalledTimes(2);
  expect(menu()?.textContent).not.toContain("memory");
  await click(".agent-mcp-head button");
  expect(api.setOverlay).toHaveBeenCalledWith({
    type: "settings",
    tab: "mcp",
    mcpSection: "internal",
  });
});

it("第三方成功调用不能覆盖当前邮件连接故障", () => {
  const turn = MOCK_RUNNING_TURN_RESULT.assistantTurn;
  const running = {
    engine: "codex" as const,
    turnId: turn.id,
    sessionId: turn.sessionId,
  };
  const trace = {
    toolName: "memory_search",
    summary: "",
    status: "allowed",
    durationMs: 1,
  };
  for (const mcpStatus of ["failed", "cancelled", undefined, "ready"]) {
    const current = {
      ...turn,
      progress: { canSteer: true, mcpStatus },
      toolTraces: [trace],
    };
    expect(hasLiveMcp(running, { [turn.sessionId]: [current] })).toBe(
      mcpStatus === "ready",
    );
  }
});
