import { act, createContext, useContext, useState } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { Sidebar } from "../src/components/shell/Sidebar";
import { LeftNavDrawer } from "../src/components/shell/LeftNavDrawer";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage, t } from "../src/i18n";
import { chatApi } from "../src/services/backendClient";
import { ChatViewProvider, useChatView } from "../src/state/ChatViewContext";
import { EMPTY_CHAT_LIST } from "../src/state/chatDetailMerge";
import type { FolderId } from "../src/types/mail";
import {
  makeChatBubble,
  makeChatDetail,
  makeChatListPayload,
} from "./chatPerfFixtures";

const Folder = createContext<[FolderId, (id: FolderId) => void]>([
  "inbox",
  vi.fn(),
]);
const workspace = {
  screen: "mail",
  setScreen: vi.fn(),
  setLeftNavOpen: vi.fn(),
  settings: INITIAL_SETTINGS,
  accounts: [{ ...INITIAL_ACCOUNTS[0], id: "acc-1" }],
  contacts: [],
};
const mailStore = {
  mails: [],
  activeAccountId: "acc-1",
  activeLabelId: null,
  searchQuery: "",
  markRead: vi.fn(),
};
vi.mock("../src/state/AppContext", () => ({
  useApp() {
    const [activeFolder, selectFolder] = useContext(Folder);
    return {
      workspace,
      mailStore: { ...mailStore, activeFolder, selectFolder },
      composeStore: {},
      toastStore: {},
    };
  },
}));
vi.mock("../src/components/shell/SidebarAccountsAndLabels", () => ({
  SidebarAccountsAndLabels: () => null,
}));
vi.mock("../src/components/shell/ProfileSwitcherCard", () => ({
  ProfileSwitcherCard: () => null,
}));

function Content() {
  const chat = useChatView();
  const [folder] = useContext(Folder);
  return (
    <output>
      {chat.viewMode === "chat"
        ? [
            chat.listData.items[0]?.displayName,
            chat.detail?.messages[0]?.id,
          ].join("/")
        : folder}
    </output>
  );
}

function Navigation({ layout }: { layout: string }) {
  const scope = useState<FolderId>("inbox");
  return (
    <Folder.Provider value={scope}>
      <ChatViewProvider>
        {layout === "drawer" ? (
          <LeftNavDrawer onContactView={vi.fn()} />
        ) : (
          <Sidebar collapsed={layout === "rail"} onContactView={vi.fn()} />
        )}
        <Content />
      </ChatViewProvider>
    </Folder.Provider>
  );
}

it.each(["wide", "rail", "drawer"])(
  "%s 从星标和稍后处理返回对话时恢复列表和正文，保留邮箱范围",
  async (layout) => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    setCurrentLanguage("zh-CN");
    vi.stubGlobal(
      "ResizeObserver",
      class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    );
    const list = vi
      .spyOn(chatApi, "listConversations")
      .mockImplementation(async ({ folder }) =>
        folder === "inbox" ? makeChatListPayload() : EMPTY_CHAT_LIST,
      );
    vi.spyOn(chatApi, "getConversationDetail").mockResolvedValue(
      makeChatDetail([makeChatBubble("m4", 400)]),
    );
    const host = document.body.appendChild(document.createElement("div"));
    const root = createRoot(host);
    const click = async (name: string) => {
      const button = [...host.querySelectorAll("button")].find(
        (node) =>
          (node.getAttribute("aria-label") || node.textContent?.trim()) ===
          name,
      );
      expect(button, name).toBeDefined();
      await act(async () => button!.click());
    };
    const content = () => host.querySelector("output")?.textContent;
    try {
      await act(async () => root.render(<Navigation layout={layout} />));
      await click(t("chat.navLabel"));
      expect(content()).toBe("Alice/m4");
      for (const folder of ["starred", "snoozed"] as const) {
        await click(t(`sidebar.${folder}`));
        expect(content()).toBe(folder);
        await click(t("chat.navLabel"));
        expect.soft(content(), folder).toBe("Alice/m4");
        expect
          .soft(list.mock.calls.at(-1)?.[0])
          .toMatchObject({ folder: "inbox", accountIds: ["acc-1"] });
      }
      await click(t("sidebar.starred"));
      await act(async () => {
        window.dispatchEvent(
          new KeyboardEvent("keydown", { key: "v", altKey: true }),
        );
      });
      expect(content()).toBe("Alice/m4");
    } finally {
      await act(async () => root.unmount());
      host.remove();
      vi.restoreAllMocks();
      vi.unstubAllGlobals();
    }
  },
);
