import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ContactsTableRows } from "../src/components/contacts/ContactsTableRows";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { ContactItem } from "../src/types/workspace";

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    viewport: "wide",
    workspace: {
      activeProfileId: "personal",
      settings: INITIAL_SETTINGS,
      addBlacklist: vi.fn(),
      toggleContactVip: vi.fn(),
      setOverlay: vi.fn(),
    },
    composeStore: { openNewCompose: vi.fn() },
    toastStore: { pushToast: vi.fn() },
  }),
}));

vi.mock("../src/components/common/scroll-fade/FadeScroll", () => ({
  FadeScroll: ({
    children,
    viewportProps,
  }: {
    children: React.ReactNode;
    viewportProps?: React.ComponentProps<"div">;
  }) => (
    <div
      data-testid="contacts-viewport"
      ref={viewportProps?.ref as React.Ref<HTMLDivElement>}
      onScroll={viewportProps?.onScroll}
    >
      {children}
    </div>
  ),
}));

const contacts: ContactItem[] = Array.from({ length: 1000 }, (_, i) => ({
  id: `contact-${i}`,
  name: `联系人 ${String(i).padStart(4, "0")}`,
  email: `person${i}@example.test`,
  alternateEmails: [],
  avatarText: "联",
  avatarTone: "blue",
  company: "Example",
  title: "Engineer",
  sourceAccountId: "acc-1",
  sourceTag: "工作",
  groups: [],
  vip: false,
  blocked: false,
  mailCount: 1,
  lastContactAt: i,
  lastContactText: "暂无往来",
}));

let root: Root;
const originalRO = globalThis.ResizeObserver;

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  globalThis.ResizeObserver = originalRO;
});

it("通讯录大列表仅渲染可视窗口，并在滚动后切换到对应区间", async () => {
  await act(async () => {
    root.render(
      <ContactsTableRows
        contacts={contacts}
        selectedId={null}
        onSelect={() => undefined}
      />,
    );
  });
  const initialRows = document.querySelectorAll(".contacts-table-row");
  expect(initialRows.length).toBeGreaterThan(0);
  expect(initialRows.length).toBeLessThan(60);
  expect(document.body.textContent).toContain("联系人 0000");

  const viewport = document.querySelector<HTMLDivElement>(
    "[data-testid='contacts-viewport']",
  )!;
  await act(async () => {
    viewport.scrollTop = 2000;
    viewport.dispatchEvent(new Event("scroll", { bubbles: true }));
  });
  const scrolledRows = document.querySelectorAll(".contacts-table-row");
  expect(scrolledRows.length).toBeLessThan(60);
  expect(document.body.textContent).toContain("联系人 0025");
  expect(document.body.textContent).not.toContain("联系人 0000");
});
