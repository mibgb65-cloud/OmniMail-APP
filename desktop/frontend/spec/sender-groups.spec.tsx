import { act, createContext, useContext } from "react";
import { createRoot } from "react-dom/client";
import { it, expect, vi } from "vitest";
import { MailListPane } from "../src/components/mail/MailListPane";
import { RulesTab } from "../src/components/settings/RulesTab";
import { INITIAL_MAILS } from "../src/data/mails";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { useMailStore } from "../src/state/useMailStore";
import { groupPreviewMails } from "../src/state/senderGroups";
import type { MailSearchQuery } from "../src/services/backendClient";

const context = createContext<unknown>(null);
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(context),
}));
vi.mock("../src/state/storageHelpers", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => true,
}));
vi.mock("../src/components/settings/automation/useAutomations", () => ({
  useAutomations: () => ({}),
}));
vi.mock("../src/components/settings/filing/SmartFiling", () => ({
  SmartFiling: () => null,
}));
const save = vi.hoisted(() => vi.fn());
vi.mock("../bindings/omnimail/services/mailservice", () => ({
  ListSenderGroups: async () => [],
  SetSenderGroup: save,
}));
const sender = { name: "通知", email: "news@example.test" };
const messages = ["a", "b", "c"].map((id, index) => ({
  ...INITIAL_MAILS[0],
  id,
  subject: "消息" + id,
  senderName: index === 1 ? "其他" : sender.name,
  senderEmail: "NEWS@example.test",
  unread: index !== 0,
}));
vi.mock("../src/services/backendClient", () => ({
  mailApi: {
    getScopedCounts: async () => ({ folders: {}, labels: {} }),
    listLabels: async () => [],
    getThreadDetail: async () => null,
    markRead: async () => undefined,
    listMessages: async (q: MailSearchQuery) => ({
      items: groupPreviewMails(
        messages,
        q.groupBySender ? [sender] : [],
        q.exactSender ?? undefined,
      ),
      totalCount: q.exactSender ? 2 : 3,
      nextCursor: "",
      hasRemoteMore: false,
      remoteTotalCount: 0,
    }),
  },
}));
let mail: ReturnType<typeof useMailStore>;
function Harness() {
  mail = useMailStore(true, true, "test");
  return (
    <context.Provider
      value={{
        mailStore: mail,
        viewport: "wide",
        workspace: {
          activeProfileId: "test",
          rules: [],
          accounts: INITIAL_ACCOUNTS,
          syncLabel: "",
          folders: [],
          settings: {},
        },
        toastStore: { pushToast: vi.fn() },
        aiStore: { hasMailSummary: () => false },
      }}
    >
      <MailListPane />
      <RulesTab />
    </context.Provider>
  );
}

it("右键和规则共用发件人组合，查看组内原信后可返回并取消", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  setCurrentLanguage("zh-CN");
  const host = document.body.appendChild(document.createElement("div"));
  const root = createRoot(host);
  const click = (selector: string) =>
    act(async () =>
      document.querySelector<HTMLButtonElement>(selector)!.click(),
    );
  const menu = async (label: string) => {
    await act(async () => {
      host
        .querySelector(".mail-card")!
        .dispatchEvent(
          new MouseEvent("contextmenu", { bubbles: true, cancelable: true }),
        );
    });
    const item = [
      ...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]'),
    ].find((b) => b.textContent === label);
    expect(item).toBeDefined();
    await act(async () => item!.click());
  };
  try {
    await act(async () => root.render(<Harness />));
    await menu("聚合此联系人");
    expect(save).toHaveBeenCalledWith("test", sender, true);
    expect(host.querySelectorAll(".mail-card")).toHaveLength(2);
    expect(host.querySelector(".sender-group-count")?.textContent).toBe("2 封");
    expect(host.querySelector(".sender-group-unread")?.textContent).toBe(
      "1 封未读",
    );
    await click(".sender-group-open");
    expect(mail.listScope().exactSender).toEqual(sender);
    expect(mail.filteredMails.map((m) => m.id)).toEqual(["a", "c"]);
    await click(".mail-card:last-child");
    expect(mail.selectedMail?.id).toBe("c");
    expect(
      host.querySelector(".sender-group-back-contact")?.textContent,
    ).toContain(sender.email);
    await click(".sender-group-back");
    expect(mail.listScope().exactSender).toBeUndefined();
    await click('.settings-section-tabs [role="tab"]:last-child');
    expect(host.querySelector(".sender-group-setting")?.textContent).toContain(
      sender.email,
    );
    await click(".sender-group-setting button");
    expect(save).toHaveBeenLastCalledWith("test", sender, false);
    expect(host.querySelectorAll(".mail-card")).toHaveLength(3);
    const fill = async (label: string, value: string) => {
      const field = host.querySelector<HTMLInputElement>(
        `input[aria-label="${label}"]`,
      )!;
      await act(async () => {
        Object.getOwnPropertyDescriptor(
          HTMLInputElement.prototype,
          "value",
        )!.set!.call(field, value);
        field.dispatchEvent(new Event("input", { bubbles: true }));
      });
    };
    await fill("发件人名称", sender.name);
    await fill("发件人邮箱", "bad");
    await click(".sender-group-form button");
    expect(host.querySelector('[role="alert"]')).toBeTruthy();
    await fill("发件人邮箱", sender.email);
    await click(".sender-group-form button");
    expect(host.querySelector(".sender-group-row")).toBeTruthy();
    await menu("取消聚合");
    expect(host.querySelector(".sender-group-setting")).toBeNull();
  } finally {
    await act(async () => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  }
});
