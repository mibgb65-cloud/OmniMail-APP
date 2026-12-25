import { act, useState } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../data/settingsDefaults";
import { setCurrentLanguage } from "../../i18n";
import type { ProxySettings } from "../../types/settings";
import { NetworkProxyCard } from "./NetworkProxyCard";

const { getStatus, testConnection } = vi.hoisted(() => ({
  getStatus: vi.fn(),
  testConnection: vi.fn(),
}));
vi.mock("../../services/profileApi", () => ({
  profileApi: {
    getProxyStatus: getStatus,
    testProxyConnection: testConnection,
  },
}));

let root: ReturnType<typeof createRoot>;
let host: HTMLDivElement;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  setCurrentLanguage("zh-CN");
  host = document.createElement("div");
  document.body.appendChild(host);
  root = createRoot(host);
  getStatus.mockResolvedValue({
    systemProxyEnabled: true,
    detectedSystemProxy: "127.0.0.1:7890",
  });
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  vi.resetAllMocks();
  vi.unstubAllGlobals();
});

function button(label: string) {
  const node = [...host.querySelectorAll("button")].find(
    (button) => button.textContent === label,
  );
  if (!node) throw new Error(`缺少按钮：${label}`);
  return node;
}

it("切换模式、聚焦代理卡片、展示测试结果并仅保存代理字段", async () => {
  const updateSettings = vi.fn(async (patch: ProxySettings) => ({
    ...patch,
    proxyProtocol: "socks5" as const,
    proxyAddress: "127.0.0.1:1080",
  }));
  function View() {
    const [settings, setSettings] = useState(INITIAL_SETTINGS);
    return (
      <NetworkProxyCard
        settings={settings}
        focus
        updateSettings={async (patch) => {
          const saved = await updateSettings(patch);
          setSettings((previous) => ({ ...previous, ...saved }));
          return saved;
        }}
      />
    );
  }

  await act(async () => root.render(<View />));
  expect(document.activeElement?.textContent).toBe("网络连接与代理");
  expect(host.textContent).toContain("已检测到系统代理 127.0.0.1:7890");
  const address = host.querySelector<HTMLInputElement>("input[maxlength]")!;
  expect(address.disabled).toBe(true);
  act(() =>
    host.querySelector<HTMLButtonElement>("button[value=off]")?.click(),
  );
  expect(address.disabled).toBe(true);
  act(() =>
    host.querySelector<HTMLButtonElement>("button[value=custom]")?.click(),
  );
  expect(address.disabled).toBe(false);
  act(() => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )?.set?.call(address, "socks5://127.0.0.1:1080");
    address.dispatchEvent(new Event("input", { bubbles: true }));
  });
  testConnection
    .mockResolvedValueOnce({ ok: true, latencyMs: 18, route: "经代理" })
    .mockResolvedValueOnce({
      ok: false,
      latencyMs: 20,
      route: "经代理",
      errorCode: "ERR_PROXY_UNREACHABLE",
    });
  await act(async () => button("测试连通性").click());
  expect(host.querySelector("[role=status]")?.textContent).toContain("18 毫秒");
  await act(async () => button("测试连通性").click());
  expect(host.querySelector("[role=status]")?.textContent).toContain(
    "ERR_PROXY_UNREACHABLE",
  );
  await act(async () => button("保存代理设置").click());
  expect(updateSettings).toHaveBeenCalledExactlyOnceWith({
    proxyMode: "custom",
    proxyProtocol: "http",
    proxyAddress: "socks5://127.0.0.1:1080",
  });
  expect(address.value).toBe("127.0.0.1:1080");
  expect(button("保存代理设置").disabled).toBe(true);
});
