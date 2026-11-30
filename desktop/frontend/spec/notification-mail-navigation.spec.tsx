import { act, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import type { MailItem } from "../src/types/mail";
import type { OverlayModal, WorkspaceScreen } from "../src/types/ui";
import { useNotificationNavigation } from "../src/state/useNotificationNavigation";
import { useMailStore } from "../src/state/useMailStore";

const api = vi.hoisted(() => ({
  getThreadDetail: vi.fn(),
  getFolderCounts: vi.fn(async () => ({})),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn(async () => ({
    items: [],
    totalCount: 0,
    nextCursor: "",
    hasRemoteMore: false,
  })),
  switchProfile: vi.fn(async () => undefined),
  read: vi.fn(async () => undefined),
}));
vi.mock("../src/services/backendClient", () => ({
  mailApi: api,
  profileApi: { switchProfile: api.switchProfile },
  parseBackendError: (err: unknown) => err,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

const target = { profileId: "profile-b", accountId: "acc-b", mailId: "msg-b" };
const message: MailItem = {
  ...INITIAL_MAILS[0],
  id: target.mailId,
  accountId: target.accountId,
  folder: "archive",
  unread: true,
};
const settingsOverlay: OverlayModal = { type: "settings", tab: "accounts" };
let root: Root;

function Fixture({
  current = "profile-b",
  lock = "",
}: {
  current?: string;
  lock?: string;
}) {
  const [screen, setScreen] = useState<WorkspaceScreen>("contacts");
  const [overlay, setOverlay] = useState(settingsOverlay as OverlayModal);
  const [view, setCompactView] = useState<"reader" | "list">("list");
  const [activeProfileId, setActiveProfileId] = useState(current);
  const [locked, setLocked] = useState(lock);
  const profiles = ["profile-a", "profile-b"].map((id) => ({
    id,
    locked: id === locked,
  }));
  const mail = useMailStore(true);
  const flow = useNotificationNavigation(
    {
      activeProfileId,
      activeProfile: profiles.find((p) => p.id === activeProfileId),
      profiles,
      overlay,
      setOverlay,
      setScreen,
      setCompactView,
    },
    mail.notificationActions.show,
    async (intent) => {
      await api.read();
      mail.notificationActions.read(intent.mailId);
    },
  );
  return (
    <>
      <button
        onClick={() => {
          mail.selectFolder("spam");
          mail.setAccountFilter("other");
          mail.selectLabel("old-label");
          mail.setFilterTab("unread");
          mail.setSearchQuery("隐藏目标");
          mail.setAdvSearch({
            from: "other",
            to: "",
            subject: "",
            accountId: "all",
            hasAttachment: true,
            dateRange: "all",
          });
          mail.listScroll.onScrollPosition(800);
        }}
      >
        设置筛选
      </button>
      <button
        onClick={() => {
          flow.setReady(true);
          flow.open(target);
        }}
      >
        点击通知
      </button>
      <button
        onClick={() => {
          setLocked("");
          setActiveProfileId(target.profileId);
          setOverlay({ type: "none" });
          flow.setProfileReady(target.profileId);
        }}
      >
        空间就绪
      </button>
      <output id="nav">
        {screen}|{overlay.type}|{view}|{activeProfileId}
      </output>
      <output id="pin">
        {overlay.type === "profile-manage"
          ? `${overlay.mode}:${overlay.targetProfileId}`
          : ""}
      </output>
      <output id="scope">
        {mail.activeFolder}|{mail.activeAccountId}|{mail.activeLabelId}|
        {mail.filterTab}|{mail.searchQuery}|{mail.advSearch.from}
      </output>
      <output id="selected">
        {mail.selectedMail?.id}|{String(mail.selectedMail?.unread)}
      </output>
      <output id="list">
        {mail.filteredMails.map((item) => item.id).join(",")}
      </output>
    </>
  );
}

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  api.getThreadDetail.mockResolvedValue(message);
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(() =>
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  }),
);

async function click(label: string) {
  const button = [...document.querySelectorAll("button")].find(
    (item) => item.textContent === label,
  );
  expect(button).toBeDefined();
  await act(async () => button?.click());
}

const text = (id: string) => document.getElementById(id)?.textContent;

it("从非邮件视图切回，并绕过正在滚动的列表延迟，清除所有过滤后定位和已读", async () => {
  await act(async () => root.render(<Fixture />));
  await click("设置筛选");
  await click("点击通知");
  expect(text("nav")).toBe("mail|none|reader|profile-b");
  expect(text("scope")).toBe("archive|acc-b||all||");
  expect(text("selected")).toBe("msg-b|false");
  expect(text("list")).toBe("msg-b");
  expect(api.getThreadDetail).toHaveBeenCalledWith("msg-b", target);
  expect(api.read).toHaveBeenCalledTimes(1);
  expect(api.listMessages).toHaveBeenCalled();
});

it("锁住的目标空间不访问正文，PIN 解锁后只恢复一次通知跳转", async () => {
  await act(async () =>
    root.render(<Fixture current="profile-a" lock="profile-b" />),
  );
  await click("点击通知");
  expect(text("pin")).toBe("unlock:profile-b");
  expect(text("list")).not.toContain("msg-b");
  expect(api.switchProfile).not.toHaveBeenCalled();
  expect(api.getThreadDetail).not.toHaveBeenCalled();
  expect(api.read).not.toHaveBeenCalled();
  await click("空间就绪");
  expect(text("list")).toBe("msg-b");
  expect(api.getThreadDetail).toHaveBeenCalledTimes(1);
});

it("自动切换未锁的目标空间；被删除的邮件降级到收件箱", async () => {
  api.getThreadDetail.mockRejectedValue({ code: "ERR_NOT_FOUND" });
  await act(async () => root.render(<Fixture current="profile-a" />));
  await click("点击通知");
  expect(api.switchProfile).toHaveBeenCalledWith("profile-b");
  expect(api.getThreadDetail).not.toHaveBeenCalled();
  await click("空间就绪");
  expect(api.getThreadDetail).toHaveBeenCalledWith("msg-b", target);
  expect(text("nav")).toBe("mail|none|list|profile-b");
  expect(text("scope")).toBe("inbox|||all||");
  expect(api.read).not.toHaveBeenCalled();
});
