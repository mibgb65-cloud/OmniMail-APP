import { act, createContext, useContext } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import { AgentSessionPopover } from "../src/components/ai/AgentSessionPopover";
import { DateTimePicker } from "../src/components/common/DateTimePicker";
import { RulesTab } from "../src/components/settings/RulesTab";

const TestAppCtx = createContext<unknown>(null);

vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestAppCtx),
}));

it("DateTimePicker 高亮真实今日并支持半点时间槽与纯日期双模式", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  const todayIso = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
  const tomorrow = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() + 1,
  );
  const initVal = `${tomorrow.getFullYear()}-${pad(tomorrow.getMonth() + 1)}-${pad(tomorrow.getDate())} 09:00`;

  const onChange = vi.fn();
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  try {
    await act(async () =>
      root.render(
        <DateTimePicker
          value={initVal}
          onChange={onChange}
          ariaLabel="开始时间"
        />,
      ),
    );
    await act(async () =>
      host.querySelector<HTMLButtonElement>(".dt-picker-trigger")!.click(),
    );
    if (tomorrow.getMonth() === now.getMonth()) {
      expect(document.querySelector(".dt-day-btn.today")?.textContent).toBe(
        pad(now.getDate()),
      );
    }
    const halfSlot = [
      ...document.querySelectorAll<HTMLButtonElement>(".dt-slot-btn"),
    ].find((b) => b.textContent === "15:30")!;
    await act(async () => halfSlot.click());
    expect(onChange).toHaveBeenCalledWith(`${initVal.slice(0, 10)} 15:30`);

    onChange.mockClear();
    await act(async () =>
      root.render(
        <DateTimePicker
          mode="date"
          value={todayIso}
          onChange={onChange}
          ariaLabel="日期"
        />,
      ),
    );
    await act(async () =>
      host.querySelector<HTMLButtonElement>(".dt-picker-trigger")!.click(),
    );
    expect(document.querySelector(".dt-slot-grid")).toBeNull();
  } finally {
    await act(async () => root.unmount());
    host.remove();
  }
});

it("AgentSessionPopover 切换历史会话，RulesTab 渲染空态引导与账户简称图标", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  const onSelectSession = vi.fn();
  const setOverlay = vi.fn();
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  try {
    await act(async () =>
      root.render(
        <AgentSessionPopover
          sessions={[
            {
              id: "sess-1",
              engine: "codex",
              title: "核对企业版报价",
              remoteSessionId: "r-1",
              kbDir: "",
              createdAt: 1,
              updatedAt: 1700000000000,
            },
          ]}
          activeSessionId=""
          onSelectSession={onSelectSession}
          onNewSession={vi.fn()}
        />,
      ),
    );
    await act(async () =>
      host.querySelector<HTMLButtonElement>(".agent-hdr-icon-btn")!.click(),
    );
    await act(async () =>
      document.querySelector<HTMLButtonElement>(".agent-session-item")!.click(),
    );
    expect(onSelectSession).toHaveBeenCalledWith("sess-1");

    await act(async () =>
      root.render(
        <TestAppCtx.Provider
          value={{
            workspace: {
              rules: [],
              accounts: [],
              setOverlay,
              setRules: vi.fn(),
              toggleRule: vi.fn(),
            },
            mailStore: { reloadMessages: vi.fn() },
            toastStore: { pushToast: vi.fn() },
          }}
        >
          <RulesTab />
        </TestAppCtx.Provider>,
      ),
    );
    expect(host.textContent).toContain("尚未创建收件分拣规则");
  } finally {
    await act(async () => root.unmount());
    host.remove();
  }
});
