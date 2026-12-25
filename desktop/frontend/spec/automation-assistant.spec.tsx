import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import { OmniProposalCard } from "../src/components/ai/omni/OmniProposalCard";
import { AutomationTab } from "../src/components/settings/automation/AutomationTab";
import {
  newTask,
  type Task,
} from "../src/components/settings/automation/tasks";
import { installResizeObserverStub } from "../src/components/ai/agentCopilotTestFixture";

const api = vi.hoisted(() => ({
  ListAutomations: vi.fn(),
  SaveAutomation: vi.fn(),
  DeleteAutomation: vi.fn(),
  OmniProposalAction: vi.fn(),
}));
const app = vi.hoisted(() => ({
  workspace: {
    activeProfileId: "test",
    accounts: [
      { id: "a", name: "A", email: "sales@example.test", provider: "gmail" },
    ],
    contacts: [],
    folders: [],
    contactGroupNames: [],
    rules: [{ id: "r", enabled: true, name: "客户询价", accountScope: "a" }],
    setOverlay: vi.fn(),
  },
  mcpStore: { keys: [] },
  mailStore: { labels: [], mails: [] },
  aiStore: { setAiOpen: vi.fn() },
  toastStore: { pushToast: vi.fn() },
}));
vi.mock("../bindings/omnimail/services/agentservice", () => api);
vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/agentEventDispatch", () => ({
  AGENT_EVENT_AUTOMATION: "event",
  onAgentEvent: () => () => {},
}));
const original: Task = {
  ...newTask(),
  id: "base",
  revision: 3,
  enabled: false,
  name: "报价跟进",
  cadence: "event",
  workflow: {
    event: "rule_hit",
    accounts: ["a"],
    target: "r",
    mode: "AND",
    actions: [{ type: "notify" }],
  },
};
const proposal: Task = {
  ...original,
  id: "proposal",
  revision: 1,
  edit: { id: original.id, revision: 3, enabled: false },
  proposedBy: "Omni AI",
  workflow: {
    ...original.workflow!,
    delay: 30,
    actions: [{ type: "star" }, { type: "todo", target: "跟进报价", days: 1 }],
  },
};
let root: Root;
beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
  api.ListAutomations.mockResolvedValue({
    tasks: [proposal, original],
    runs: [],
  });
  api.OmniProposalAction.mockImplementation(
    async (_profile, _turn, _id, confirm) => ({
      saved: confirm ? "proposal" : "",
    }),
  );
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});
function button(name: string) {
  const el = [...document.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === name,
  );
  expect(el, name).toBeDefined();
  return el!;
}
async function click(name: string) {
  await act(async () => button(name).click());
}
async function review() {
  await act(async () =>
    root.render(
      <AutomationTab seed={{ reviewId: "proposal" }} onConnect={vi.fn()} />,
    ),
  );
}
it("预览按时间运行的建议时显示完整间隔", async () => {
  const item = {
    id: "P1",
    kind: "configure_automation",
    title: "定时整理",
    ref: "",
    body: "",
    start: "",
    end: "",
    event: "schedule",
    cadence: "interval",
    interval: 90,
  };
  await act(async () =>
    root.render(<OmniProposalCard item={item} turnId="turn" />),
  );
  expect(document.body.textContent).toContain("每隔 90 分钟");
});
it("助手的修改卡直达提案，核对差异后沿用原任务的暂停状态", async () => {
  await act(async () =>
    root.render(
      <OmniProposalCard
        item={{
          id: "P1",
          kind: "configure_automation",
          title: proposal.name,
          ref: "",
          editing: true,
          start: "",
          end: "",
          body: "",
          event: "rule_hit",
          operations: ["star", "todo"],
        }}
        turnId="turn"
      />,
    ),
  );
  expect(document.body.textContent).toContain("命中收件规则");
  expect(document.body.textContent).not.toContain("Invalid Date");
  await click("查看并确认");
  expect(app.workspace.setOverlay).toHaveBeenCalledWith({
    type: "settings",
    tab: "automation",
    automationSeed: { reviewId: "proposal" },
  });
  await review();
  const diff = document.querySelector(".automation-diff")?.textContent;
  expect(diff).toContain("发送桌面通知");
  expect(diff).toContain("跟进报价");
  expect(document.body.textContent).toContain("任务保持暂停");
  expect(api.SaveAutomation).not.toHaveBeenCalled();
  await click("确认修改");
  expect(api.SaveAutomation).toHaveBeenCalledWith(
    "test",
    expect.objectContaining({
      id: "proposal",
      enabled: false,
      edit: proposal.edit,
    }),
  );
});
it("原任务有变化时阻止覆盖，放弃建议只删除该提案", async () => {
  api.ListAutomations.mockResolvedValue({
    tasks: [proposal, { ...original, revision: 4 }],
    runs: [],
  });
  await review();
  expect(button("确认修改").disabled).toBe(true);
  await click("放弃建议");
  await click("放弃建议");
  expect(api.DeleteAutomation).toHaveBeenCalledWith("test", "proposal", 1);
  expect(api.SaveAutomation).not.toHaveBeenCalled();
});
it("新建建议显示完整编辑器，保留确认后启用及从设置返回助手的入口", async () => {
  api.ListAutomations.mockResolvedValue({
    tasks: [{ ...proposal, edit: undefined }],
    runs: [],
  });
  await review();
  await click("确认并启用");
  expect(api.SaveAutomation).toHaveBeenCalledWith(
    "test",
    expect.objectContaining({ enabled: true }),
  );
  await click("打开 AI 助手");
  expect(app.aiStore.setAiOpen).toHaveBeenCalledWith(true);
});
