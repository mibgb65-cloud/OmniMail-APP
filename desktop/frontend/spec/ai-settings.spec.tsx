import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  installResizeObserverStub,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import {
  AiSettingsTab,
  AiSettingsModeBadge,
} from "../src/components/settings/AiSettingsTab";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { AiSettingsSection } from "../src/types/ui";

const Context = createContext<unknown>(null);
const api = vi.hoisted(() => ({
  getApiKeyMask: vi.fn(),
  fetchModels: vi.fn(),
  testConnection: vi.fn(),
  saveProviderConfig: vi.fn(),
  clearApiKey: vi.fn(),
  updateAppSettings: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(Context),
}));
vi.mock("../src/services/backendClient", () => ({
  aiApi: api,
  profileApi: api,
  parseBackendError: (e: Error) => e,
}));
function Harness({ initial = "model" }: { initial?: AiSettingsSection }) {
  const [settings, setSettings] = useState({
    ...INITIAL_SETTINGS,
    aiEnabled: false,
    aiModel: "gpt-4.1-mini",
  });
  const [section, setSection] = useState(initial);
  const workspace = {
    activeProfileId: "work",
    settings,
    applySettingsFromBackend: (patch: object) =>
      setSettings((prev) => ({ ...prev, ...patch })),
  };
  return (
    <Context.Provider value={{ workspace, toastStore: { pushToast: vi.fn() } }}>
      {section === "model" && <AiSettingsModeBadge />}
      <AiSettingsTab section={section} onSectionChange={setSection} />
    </Context.Provider>
  );
}
let root: Root;
const button = (text: string) =>
  Array.from(document.querySelectorAll("button")).find(
    (el) => el.textContent?.trim() === text,
  )!;
const click = (label: string) => act(async () => button(label).click());
const control = (label: string) =>
  document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
beforeEach(() => {
  vi.useFakeTimers();
  vi.resetAllMocks();
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  api.getApiKeyMask.mockResolvedValue("");
  api.updateAppSettings.mockImplementation(
    async (_profileId: string, patch: object) => patch,
  );
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("首次配置不误报改动，测试不保存，换密钥后重新获取模型，移除后重置", async () => {
  await act(async () => root.render(<Harness />));
  expect(document.body.textContent).not.toContain("尚未保存");
  expect(button("获取模型").disabled).toBe(true);
  const key = document.querySelector<HTMLInputElement>(
    'input[type="password"]',
  )!;
  await act(async () => setNativeInputValue(key, "fixture"));
  expect(button("保存设置").disabled).toBe(true);
  api.fetchModels.mockResolvedValue(["example", "gpt-4.1-mini"]);
  await click("获取模型");
  expect(control("模型").textContent).toContain("gpt-4.1-mini");
  api.testConnection.mockResolvedValue({ ok: true, latencyMs: 23 });
  await click("测试连接");
  expect(document.body.textContent).toContain("连接成功 · 23 毫秒");
  expect(api.saveProviderConfig).not.toHaveBeenCalled();
  const saved = {
    aiProvider: "openai",
    aiModel: "gpt-4.1-mini",
    aiBaseUrl: "",
    aiApiKeyMasked: "••••",
  };
  api.saveProviderConfig.mockResolvedValue(saved);
  await click("保存设置");
  expect(key.value).toBe("");
  expect(button("保存设置").disabled).toBe(true);
  expect(document.body.textContent).toContain("开启上方开关即可使用");
  await act(async () => control("启用 Omni AI").click());
  expect(document.body.textContent).not.toContain("开启上方开关即可使用");
  await act(async () => setNativeInputValue(key, "replacement"));
  expect(document.body.textContent).toContain("重新获取模型");
  expect(button("测试连接").disabled).toBe(true);
  api.fetchModels.mockResolvedValue(["another-model"]);
  await click("获取模型");
  expect(control("模型").textContent).toContain("another-model");
  api.clearApiKey.mockResolvedValue({ ...saved, aiApiKeyMasked: "" });
  await click("移除密钥");
  expect(control("模型").textContent).toContain("请先填写");
  expect(document.body.textContent).not.toContain("尚未保存");
});

it("直达记忆后，键盘切换保留草稿，开关和共享字段分别保存", async () => {
  await act(async () => root.render(<Harness initial="memory" />));
  expect(document.querySelector(".ai-provider-settings")).toBeNull();
  const field = document.querySelector("textarea")!;
  await act(async () => setNativeInputValue(field, "每次列出三点"));
  await act(async () => control("问答记忆").click());
  expect(api.updateAppSettings).toHaveBeenLastCalledWith("work", {
    aiIncludeChatHistory: false,
  });
  await act(async () => {
    button("偏好与记忆").dispatchEvent(
      new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true }),
    );
  });
  expect(document.activeElement).toBe(button("共享与隐私"));
  expect(button("共享与隐私").getAttribute("aria-selected")).toBe("true");
  await act(async () => control("发件人姓名").click());
  expect(api.updateAppSettings).toHaveBeenLastCalledWith("work", {
    aiIncludeSenderName: true,
  });
  await click("偏好与记忆");
  expect(document.querySelector("textarea")?.value).toBe("每次列出三点");
  expect(api.updateAppSettings).toHaveBeenCalledTimes(2);
});
