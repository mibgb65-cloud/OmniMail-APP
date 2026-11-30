import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { INITIAL_ACCOUNTS } from "../../data/accounts";
import { setCurrentLanguage } from "../../i18n";
import type { EmailAccount } from "../../types/account";
import { SyncStatusPopover } from "./SyncStatusPopover";

let accounts: EmailAccount[] = [];
const syncAccount = vi.fn();
vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts },
    triggerSyncAll: vi.fn(),
    triggerSyncAccount: syncAccount,
    toastStore: { pushToast: vi.fn() },
  }),
}));

it("保持连接健康时分别显示 SSE 在线和轮询降级，并提供同步操作", () => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  accounts = [
    {
      ...INITIAL_ACCOUNTS[0],
      id: "a",
      protocol: "jmap",
      status: "connected",
      jmapPushState: "sse_connected",
    },
    {
      ...INITIAL_ACCOUNTS[0],
      id: "b",
      protocol: "jmap",
      status: "connected",
      imapIdle: true,
      jmapPushState: "polling_fallback",
    },
  ];
  document.body.innerHTML =
    "<button id='anchor'></button><div id='mount'></div>";
  const root = createRoot(document.getElementById("mount")!);
  act(() =>
    root.render(
      <SyncStatusPopover
        open
        anchorRef={{ current: document.getElementById("anchor") }}
        onClose={() => {}}
      />,
    ),
  );
  try {
    const badges = [...document.querySelectorAll(".jmap-protocol-badge")];
    expect(badges.map((badge) => badge.textContent)).toEqual([
      "JMAP · SSE",
      "JMAP · 轮询",
    ]);
    const fallbackRow = badges[1].closest(".jmap-sync-row");
    const buttons = Array.from(fallbackRow?.querySelectorAll("button") ?? []);
    expect(buttons.map((button) => button.textContent)).toEqual([
      "重连 SSE",
      "立即同步",
    ]);
    act(() => buttons[1].click());
    expect(syncAccount).toHaveBeenCalledWith("b");
  } finally {
    act(() => root.unmount());
    vi.unstubAllGlobals();
  }
});
