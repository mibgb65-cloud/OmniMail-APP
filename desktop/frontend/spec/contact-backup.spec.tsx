import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, vi, expect, it } from "vitest";
import { ContactBackupModal } from "../src/components/contacts/backup/ContactBackupModal";
import { setCurrentLanguage } from "../src/i18n";

const api = vi.hoisted(() => ({
  GetContactSync: vi.fn(),
  EnableContactSync: vi.fn(),
  DisableContactSync: vi.fn(),
  BackupContacts: vi.fn(),
  ListContactBackups: vi.fn(),
  RestoreContacts: vi.fn(),
  listContactsForProfile: vi.fn(),
  listGroupNames: vi.fn(),
}));
const workspace = {
  activeProfileId: "p",
  setOverlay: vi.fn(),
  setContacts: vi.fn(),
  setContactGroupNames: vi.fn(),
  accounts: [
    {
      id: "jmap",
      provider: "jmap",
      protocol: "jmap",
      email: "other@example.test",
      isDefault: true,
    },
    {
      id: "account",
      provider: "imap",
      protocol: "imap",
      imap: { host: "imap.example.test", port: 993 },
      email: "account@example.test",
    },
  ],
};
const toastStore = { pushToast: vi.fn() };
vi.mock("@wailsio/runtime", () => ({ Events: { On: () => () => {} } }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace, toastStore }),
}));
vi.mock("../bindings/omnimail/services/contactservice", () => api);
vi.mock("../src/services/contactGroups", () => api);
vi.mock("../src/services/backendClient", () => ({
  contactApi: api,
  parseBackendError: () => ({ message: "error" }),
}));
let root: Root;
function button(name: string) {
  const el = Array.from(document.querySelectorAll("button")).find(
    (b) => b.textContent === name,
  );
  if (!el) throw new Error("Missing " + name);
  return el;
}
async function type(index: number, value: string) {
  await act(async () => {
    const input = document.querySelectorAll<HTMLInputElement>(
      "input[type=password]",
    )[index];
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}
beforeEach(async () => {
  vi.clearAllMocks();
  api.GetContactSync.mockResolvedValue({ accountId: "" });
  setCurrentLanguage("zh-CN");
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  await act(async () => root.render(<ContactBackupModal />));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});

it("备份只在明确点击后写入所选的 IMAP 邮箱，密码需两次一致", async () => {
  await act(async () => button("备份").click());
  expect(api.ListContactBackups).not.toHaveBeenCalled();
  expect(api.BackupContacts).not.toHaveBeenCalled();
  const sample = "x".repeat(10);
  await type(0, sample);
  await type(1, "y".repeat(10));
  expect(button("加密备份").disabled).toBe(true);
  await type(1, sample);
  api.BackupContacts.mockResolvedValue({ contacts: 3, groups: 2, added: 0 });
  await act(async () => button("加密备份").click());
  expect(api.BackupContacts).toHaveBeenCalledExactlyOnceWith(
    "p",
    "account",
    sample,
  );
  expect(workspace.setOverlay).toHaveBeenCalledWith({ type: "none" });
});

it("恢复只读所选版本，成功后同时刷新本机通讯录与分组", async () => {
  const version = { uid: 4, validity: 7, savedAt: 123456789 };
  api.ListContactBackups.mockResolvedValue([version]);
  api.RestoreContacts.mockResolvedValue({ contacts: 2, groups: 2, added: 1 });
  api.listContactsForProfile.mockResolvedValue([{ id: "new" }]);
  api.listGroupNames.mockResolvedValue(["Team"]);
  await act(async () => button("恢复").click());
  expect(api.ListContactBackups).toHaveBeenCalledWith("p", "account");
  const sample = "g".repeat(10);
  await type(0, sample);
  await act(async () => button("合并到本机").click());
  expect(api.RestoreContacts).toHaveBeenCalledExactlyOnceWith(
    "p",
    "account",
    sample,
    version,
  );
  expect(workspace.setContacts).toHaveBeenCalledWith([{ id: "new" }]);
  expect(workspace.setContactGroupNames).toHaveBeenCalledWith(["Team"]);
  expect(api.BackupContacts).not.toHaveBeenCalled();
});

it("新电脑只需首次设置同步密码，开启和关闭均操作当前邮箱", async () => {
  const pass = "q".repeat(10);
  expect(api.EnableContactSync).not.toHaveBeenCalled();
  await type(0, pass);
  await type(1, pass);
  api.GetContactSync.mockResolvedValueOnce({
    accountId: "account",
    lastSuccess: 1234567890,
  });
  await act(async () => button("开启双向同步").click());
  expect(api.EnableContactSync).toHaveBeenCalledWith("p", "account", pass);
  expect(document.querySelector("input[type=password]")).toBeNull();
  await act(async () => button("在本机关闭同步").click());
  expect(api.DisableContactSync).toHaveBeenCalledWith("p", "account");
  expect(api.BackupContacts).not.toHaveBeenCalled();
});
