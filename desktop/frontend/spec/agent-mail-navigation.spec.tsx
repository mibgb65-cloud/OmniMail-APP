import { act, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import {
  AGENT_EVENT_UI_NAVIGATE,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import { useAgentRuntime } from "../src/state/useAgentRuntime";
import { useMailStore } from "../src/state/useMailStore";
import type { MailItem } from "../src/types/mail";

const api = vi.hoisted(() => ({
  getThreadDetail: vi.fn(),
  markNotificationRead: vi.fn(async () => undefined),
  confirmMailNavigation: vi.fn(async () => undefined),
  syncWorkspaceContext: vi.fn(async () => undefined),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn(),
  getFolderCounts: vi.fn(async () => ({})),
  pushToast: vi.fn(),
  setAiOpen: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  mailApi: api,
  agentApi: api,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("@wailsio/runtime", () => ({ Events: { On: () => () => {} } }));
vi.mock("../src/state/useMcpStore", () => ({ useMcpStore: () => ({}) }));
vi.mock("../src/state/useAgentStore", () => ({ useAgentStore: () => ({}) }));
vi.mock("../src/state/useAgentReferences", () => ({
  useAgentReferences: () => ({}),
}));
vi.mock("../src/components/ai/references/useWindowSource", () => ({
  useWindowSource: () => ({}),
}));

const first = {
  ...INITIAL_MAILS[0],
  id: "first",
  accountId: "a",
  unread: false,
};
const older: MailItem = {
  ...first,
  id: "older",
  accountId: "b",
  folder: "archive",
  unread: true,
};
const target = { profileId: "work", accountId: "b", mailId: "older" };
let root: Root;
let mail: ReturnType<typeof useMailStore>;
let runtime: ReturnType<typeof useAgentRuntime>;
function Fixture({
  profile = "work",
  locked = false,
}: {
  profile?: string;
  locked?: boolean;
}) {
  const [screen, setScreen] = useState("mail");
  const [compactView, setCompactView] = useState("list");
  const [mailViewMode, setMailViewMode] = useState("list");
  mail = useMailStore(true);
  const app = {
    workspace: {
      activeProfileId: profile,
      activeProfile: { locked },
      screen,
      setScreen,
      compactView,
      setCompactView,
      overlay: { type: "none" },
    },
    mailStore: mail,
    aiStore: api,
    toastStore: api,
    composeStore: {},
    mailViewMode,
    setMailViewMode,
    viewport: "compact",
  };
  runtime = useAgentRuntime(
    app as unknown as Parameters<typeof useAgentRuntime>[0],
  );
  return (
    <output>
      {screen}|{mailViewMode}|{compactView}|{mail.selectedMail?.id}
    </output>
  );
}

beforeEach(async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  api.listMessages.mockResolvedValue({
    items: [first],
    totalCount: 200,
    nextCursor: "next",
  });
  api.getThreadDetail.mockImplementation(async (id: string) =>
    id === first.id ? first : older,
  );
  root = createRoot(document.body.appendChild(document.createElement("div")));
  await act(async () => root.render(<Fixture />));
});
afterEach(() =>
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  }),
);

function jump(requestId = "jump") {
  emitAgentEvent(AGENT_EVENT_UI_NAVIGATE, {
    route: "mail",
    folder: "inbox",
    searchQuery: "old",
    requestId,
    ...target,
  });
}

it("列表外的邮件按原信定位，刷新后仍选中，阅读区切换后才确认", async () => {
  expect(mail.selectedMail?.id).toBe(first.id);
  await act(async () => {
    mail.setFilterTab("unread");
    mail.setSearchQuery("filter");
    mail.selectLabel("label");
  });
  let confirmedView: string | null | undefined;
  api.confirmMailNavigation.mockImplementationOnce(async () => {
    confirmedView = document.querySelector("output")?.textContent;
  });
  await act(async () => jump());
  expect(confirmedView).toBe("mail|list|reader|older");
  expect(api.getThreadDetail).toHaveBeenCalledWith("older", target);
  expect(mail.activeFolder).toBe("archive");
  expect(mail.activeAccountId).toBe("b");
  expect(mail.activeLabelId).toBeNull();
  expect(mail.filterTab).toBe("all");
  expect(mail.searchQuery).toBe("");
  expect(api.confirmMailNavigation).toHaveBeenCalledWith("jump", target, true);
  expect(api.setAiOpen).toHaveBeenCalledWith(false);
  expect(api.markNotificationRead).toHaveBeenCalledWith(target);
  await act(async () => mail.reloadMessages());
  expect(mail.selectedMail?.id).toBe("older");
  expect(mail.selectedMail?.unread).toBe(false);
  expect(api.confirmMailNavigation).toHaveBeenCalledTimes(1);
});

it("邮件已删除或返回同会话的别封邮件时保留原选择并报错", async () => {
  for (const result of [null, first, { ...older, accountId: "wrong" }]) {
    api.getThreadDetail.mockResolvedValueOnce(result);
    await act(async () => jump());
    expect(mail.selectedMail?.id).toBe(first.id);
    expect(api.confirmMailNavigation).toHaveBeenLastCalledWith(
      "jump",
      target,
      false,
    );
  }
  expect(api.pushToast).toHaveBeenCalledTimes(3);
  expect(api.markNotificationRead).not.toHaveBeenCalled();
});

it("新点击的资料优先，迟到的跳转不能抢回阅读区", async () => {
  const slow = Promise.withResolvers<MailItem>();
  api.getThreadDetail.mockReturnValueOnce(slow.promise);
  await act(async () => jump());
  expect(api.confirmMailNavigation).not.toHaveBeenCalled();
  await act(async () =>
    runtime.agentBridge.openMail(first.id, { accountId: "a" }),
  );
  await act(async () => slow.resolve(older));
  expect(api.confirmMailNavigation).toHaveBeenCalledWith("jump", target, false);
  expect(mail.selectedMail?.id).toBe(first.id);
  expect(api.markNotificationRead).not.toHaveBeenCalled();
});

it("工作空间锁定或切换后忽略旧回调和不匹配的请求", async () => {
  const slow = Promise.withResolvers<MailItem>();
  api.getThreadDetail.mockReturnValueOnce(slow.promise);
  await act(async () => jump());
  await act(async () => root.render(<Fixture locked />));
  await act(async () => slow.resolve(older));
  await act(async () => jump("locked"));
  await act(async () => root.render(<Fixture profile="other" />));
  await act(async () => jump("wrong"));
  expect(api.confirmMailNavigation.mock.calls).toEqual([
    ["jump", target, false],
    ["locked", target, false],
  ]);
  expect(mail.selectedMail?.id).toBe(first.id);
  expect(api.markNotificationRead).not.toHaveBeenCalled();
});
