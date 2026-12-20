import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { MailListPane } from "../src/components/mail/MailListPane";
import { countForFolder } from "../src/components/shell/sidebarFolders";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { useMailStore } from "../src/state/useMailStore";
import type { FolderId } from "../src/types/mail";

const counts = { drafts: 10, sent: 4, archive: 3, starred: 9, snoozed: 8 };
const list = vi.hoisted(() =>
  vi.fn(async (query: { folder?: string; tab?: string }) => ({
    items: [],
    totalCount: query.folder === "drafts" && query.tab === "all" ? 10 : 0,
    nextCursor: "",
    hasRemoteMore: false,
    remoteTotalCount: 0,
  })),
);
vi.mock("../src/services/backendClient", () => ({
  mailApi: {
    listMessages: list,
    getScopedCounts: async () => ({ folders: counts, labels: {} }),
    listLabels: async () => [],
  },
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/components/mail/MailListBody", () => ({
  MailListBody: () => null,
}));
let mail: ReturnType<typeof useMailStore>;
let viewport = "wide";
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts: INITIAL_ACCOUNTS.slice(0, 2), syncLabel: "" },
    mailStore: mail,
    viewport,
    scopeUnreadCount: 2,
  }),
}));

function Harness() {
  mail = useMailStore(true);
  return <MailListPane />;
}

it("从未读切到发件、草稿、归档、垃圾邮件和回收站时，列表和查询同步切回全部", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  const host = document.body.appendChild(document.createElement("div"));
  const root = createRoot(host);
  const open = (folder: FolderId) => act(async () => mail.selectFolder(folder));
  const tabs = () => [
    ...host.querySelectorAll<HTMLButtonElement>('[role="tab"]'),
  ];
  try {
    await act(async () => root.render(<Harness />));
    for (const folder of [
      "drafts",
      "sent",
      "outbox",
      "scheduled",
      "archive",
      "spam",
      "trash",
    ] as const) {
      await open("inbox");
      await act(async () => tabs()[1].click());
      expect(mail.listScope().tab).toBe("unread");
      await open(folder);
      expect(list.mock.calls.at(-1)?.[0]).toMatchObject({ folder, tab: "all" });
      expect(tabs().map((button) => button.textContent)).toEqual([
        "全部",
        "星标",
        "附件",
      ]);
      expect(tabs()[0].getAttribute("aria-selected")).toBe("true");
      expect(host.querySelector(".list-subtitle")?.textContent).not.toContain(
        "未读",
      );
      if (folder === "drafts")
        expect(host.querySelector(".list-subtitle")?.textContent).toContain(
          "10 封邮件",
        );
    }
    expect(countForFolder([], "drafts", counts)).toBe(10);
    expect(countForFolder([], "sent", counts)).toBe(0);
    expect(countForFolder([], "archive", counts)).toBe(0);
    for (const folder of [
      "starred",
      "snoozed",
      "inbox",
      "imap:work",
    ] as const) {
      await open(folder);
      expect(tabs()[1].textContent).toBe("未读 2");
    }
    viewport = "compact";
    await open("drafts");
    expect(host.querySelector(".list-unread-badge")).toBeNull();
    await act(async () => tabs()[2].click());
    expect(mail.listScope().tab).toBe("attachments");
    await open("archive");
    expect(mail.listScope().tab).toBe("attachments");
  } finally {
    viewport = "wide";
    await act(async () => root.unmount());
    host.remove();
  }
});
