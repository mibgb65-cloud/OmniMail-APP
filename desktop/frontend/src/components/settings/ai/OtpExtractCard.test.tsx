import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { setCurrentLanguage } from "../../../i18n";
import type { OtpSettings } from "../../../types/settings";
import { OtpExtractCard } from "./OtpExtractCard";

let settings: OtpSettings;
const { save, test, clear } = vi.hoisted(() => ({
  save: vi.fn(),
  test: vi.fn(),
  clear: vi.fn(),
}));

vi.mock("../../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      settings,
      applySettingsFromBackend: (next: OtpSettings) => {
        settings = next;
      },
    },
  }),
}));
vi.mock("../../../services/otpApi", () => ({ otpApi: { save, test, clear } }));
vi.mock("../../../services/backendClient", () => ({
  parseBackendError: () => ({}),
}));

let root: Root;
function button(text: string) {
  const match = [...document.querySelectorAll("button")].find(
    (el) => el.textContent === text,
  );
  if (!match) throw new Error(`未渲染按钮：${text}`);
  return match;
}

beforeEach(async () => {
  vi.resetAllMocks();
  save.mockImplementation(async (patch) => ({ ...settings, ...patch }));
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  settings = { ...INITIAL_SETTINGS };
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  await act(async () => root.render(<OtpExtractCard />));
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("切换本地模式、确认启用并持久化通知和复制开关", async () => {
  await act(async () => button("仅在本机提取").click());
  expect(save).toHaveBeenCalledWith({ otpEngine: "local" });
  expect(document.querySelector("input[type=password]")).toBeNull();
  const toggle = (label: string) =>
    document.querySelector<HTMLButtonElement>(
      `[role='switch'][aria-label='${label}']`,
    )!;
  await act(async () => toggle("自动提取新邮件验证码").click());
  expect(save).toHaveBeenCalledTimes(1);
  await act(async () => button("同意并开启").click());
  expect(save).toHaveBeenCalledWith({ otpExtractEnabled: true });
  await act(async () => toggle("系统通知显示明文验证码").click());
  await act(async () => toggle("收到后自动写入剪贴板").click());
  expect(save).toHaveBeenCalledWith({ otpShowCodeInSystemToast: false });
  expect(save).toHaveBeenCalledWith({ otpAutoCopyToClipboard: true });
  await act(async () => button("Clairic 和本机提取").click());
  expect(settings.otpEngine).toBe("local");
  expect(document.body.textContent).toContain("2,000 字符");
  await act(async () => button("同意并开启").click());
  expect(document.querySelector("input[type=password]")).not.toBeNull();
});

it("测试连接显示样例和 Pass，失败不保存配置", async () => {
  test.mockResolvedValueOnce({
    ok: true,
    code: "482910",
    confidence: 0.999,
    passes: 1,
    latencyMs: 80,
  });
  test.mockResolvedValueOnce({ ok: false });
  await act(async () => button("测试连接").click());
  expect(
    document.querySelector(".ai-provider-feedback")?.textContent,
  ).toContain("样例 482910 · 置信度 99.9% · 1 Pass · 80 ms");
  await act(async () => button("测试连接").click());
  expect(document.querySelector("[role=alert]")?.textContent).toContain(
    "连接失败，请检查代理、网关和令牌的 Workers AI 权限。",
  );
  expect(save).not.toHaveBeenCalled();
});
