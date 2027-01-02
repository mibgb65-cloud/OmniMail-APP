import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, it, vi, expect } from "vitest";
import { installResizeObserverStub } from "../src/components/ai/agentCopilotTestFixture";
import {
  TaskConversation,
  TurnTasks,
} from "../src/components/ai/automation/TaskConversation";
import { TaskHistory } from "../src/components/ai/automation/TaskHistory";
import { OmniProposalCard } from "../src/components/ai/omni/OmniProposalCard";
import { newTask } from "../src/components/settings/automation/tasks";
import { setCurrentLanguage } from "../src/i18n";
const api = vi.hoisted(() => ({
  ListAutomations: vi.fn(),
  AutomationHistory: vi.fn(),
  ManageAutomation: vi.fn(),
  SaveAutomation: vi.fn(),
  OmniProposalAction: vi.fn(),
  OpenAutomationRun: vi.fn(),
}));
const app = vi.hoisted(() => ({
  workspace: {
    activeProfileId: "test",
    accounts: [],
    contacts: [],
    folders: [],
    contactGroupNames: [],
    rules: [],
    setOverlay: vi.fn(),
  },
  agentStore: { activeEngine: "codex", selectSession: vi.fn(), engines: [] },
  mcpStore: { keys: [] },
  mailStore: { labels: [], mails: [] },
  toastStore: { pushToast: vi.fn() },
}));
vi.mock("../bindings/omnimail/services/agentservice", () => api);
vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/agentEventDispatch", () => ({
  AGENT_EVENT_AUTOMATION: "event",
  onAgentEvent: () => () => {},
}));
const task = {
  ...newTask(),
  id: "t1",
  engine: "codex",
  options: { model: "task-model", access: "read" },
  name: "每日汇总",
  prompt: "总结今日待办",
  revision: 2,
  workflow: { event: "schedule", actions: [{ type: "agent" }], mode: "AND" },
};
const preview = {
  id: "P1",
  kind: "configure_automation",
  title: task.name,
  ref: "",
  body: task.prompt,
  start: "",
  end: "",
  event: "schedule",
};
let root: Root;
beforeEach(() => {
  vi.clearAllMocks();
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
  api.ListAutomations.mockResolvedValue({ tasks: [task], runs: [] });
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
});
async function click(title: string) {
  const btn = [...document.querySelectorAll("button")].find(
    (item) => item.textContent?.trim() === title,
  );
  expect(btn, title).toBeDefined();
  await act(async () => btn!.click());
}
it("在原回合核对授权和模型，直接启用", async () => {
  const proposal = {
    ...task,
    id: "p",
    revision: 1,
    proposedBy: "Omni AI",
    originTurn: "turn",
    enabled: false,
  };
  api.OmniProposalAction.mockImplementation(async (_p, _t, _id, confirm) => ({
    saved: confirm ? "p" : "",
  }));
  api.ListAutomations.mockResolvedValueOnce({
    tasks: [],
    runs: [],
  }).mockResolvedValueOnce({ tasks: [proposal], runs: [] });
  await act(async () =>
    root.render(
      <TaskConversation>
        <OmniProposalCard turnId="turn" item={preview} />
        <TurnTasks turn="turn" />
      </TaskConversation>,
    ),
  );
  await click("查看并确认");
  expect(app.workspace.setOverlay).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain("task-model");
  expect(document.body.textContent).toContain("自动读取工作空间");
  expect(api.SaveAutomation).not.toHaveBeenCalled();
  await click("确认并启用");
  expect(api.SaveAutomation).toHaveBeenCalledWith(
    "test",
    expect.objectContaining({ id: "p", enabled: true, options: task.options }),
  );
});
it("管理建议在展开前明确显示操作名称", async () => {
  api.OmniProposalAction.mockResolvedValue({});
  const item = { ...preview, operation: "archive", editing: true };
  await act(async () =>
    root.render(<OmniProposalCard item={item} turnId="turn" />),
  );
  expect(document.body.textContent).toContain("归档任务");
  expect(document.body.textContent).not.toContain("编辑任务");
});
it("到期的一次性任务可以重跑，隐藏无效的启用入口", async () => {
  const ended = {
    ...task,
    cadence: "once",
    enabled: false,
    localDate: "2020-01-01",
  };
  const run = {
    id: 15,
    taskId: task.id,
    status: "completed",
    name: task.name,
    queuedAt: 12,
  };
  api.ListAutomations.mockResolvedValue({ tasks: [ended], runs: [run] });
  api.AutomationHistory.mockResolvedValue([run]);
  await act(async () =>
    root.render(<TaskHistory query="" locked={false} close={vi.fn()} />),
  );
  await click(task.name + "已结束");
  const text = document.body.textContent!;
  expect(text).not.toContain("启用任务");
  expect(text).toContain("重新执行");
  expect(text.split(task.name)).toHaveLength(2);
});
it("按任务展开记录，重跑需再次确认，追问进入原会话", async () => {
  const close = vi.fn();
  const pending = {
    id: 15,
    taskId: "t1",
    turnId: "a",
    sessionId: "s",
    status: "failed",
    queuedAt: 12,
    model: "previous",
    engine: "codex",
    receipts: [{ state: "pending_approval", approvalId: "ap" }],
  };
  api.AutomationHistory.mockResolvedValue([pending]);
  api.OpenAutomationRun.mockResolvedValue({ engine: "codex", id: "s" });
  app.agentStore.selectSession.mockResolvedValue(true);
  await act(async () =>
    root.render(<TaskHistory query="" locked={false} close={close} />),
  );
  expect(api.AutomationHistory).not.toHaveBeenCalled();
  await click(task.name);
  expect(api.AutomationHistory).toHaveBeenCalledWith("test", "t1", 0);
  expect(document.body.textContent).toContain("previous");
  expect(document.body.textContent).toContain("待审批");
  expect(
    Array.from(document.querySelectorAll("button"), (b) => b.textContent),
  ).not.toContain("重新执行");
  api.AutomationHistory.mockResolvedValue([
    { ...pending, receipts: [{ state: "sent" }] },
  ]);
  await click("刷新");
  await click("重新执行");
  expect(document.body.textContent).toContain("只读复核");
  expect(api.ManageAutomation).not.toHaveBeenCalled();
  await click("确认操作");
  expect(api.ManageAutomation).toHaveBeenCalledWith(
    "test",
    "t1",
    2,
    "retry",
    15,
  );
  await click("打开并追问");
  expect(app.agentStore.selectSession).toHaveBeenCalledWith("s", "codex");
  expect(close).toHaveBeenCalledOnce();
});
