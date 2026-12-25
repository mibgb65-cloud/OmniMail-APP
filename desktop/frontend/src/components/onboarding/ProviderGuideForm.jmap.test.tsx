import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import { ProviderGuideModal } from "./ProviderGuideModal";

const startCredentialConnect = vi.fn();
vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      screen: "onboarding",
      setOverlay: vi.fn(),
      setScreen: vi.fn(),
    },
    connectStore: { startCredentialConnect },
  }),
}));

let root: Root;
beforeEach(() => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  startCredentialConnect.mockClear();
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(() => {
  act(() => root.unmount());
  vi.unstubAllGlobals();
});

function click(text: string) {
  const button = Array.from(
    document.querySelectorAll<HTMLButtonElement>("button"),
  ).find((el) => el.textContent?.includes(text));
  expect(button).toBeDefined();
  act(() => button?.click());
}

function input(selector: string, value: string) {
  const el = document.querySelector<HTMLInputElement>(selector);
  expect(el).not.toBeNull();
  act(() => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )?.set?.call(el, value);
    el?.dispatchEvent(new Event("input", { bubbles: true }));
  });
}

it("Fastmail 默认 Bearer 并在高级设置中预填官方 Session 地址", () => {
  act(() => root.render(<ProviderGuideModal provider="fastmail" />));
  expect(document.querySelector(".jmap-protocol-badge")?.textContent).toBe(
    "令牌登录（Bearer Token）",
  );
  expect(document.querySelector('input[autocomplete="username"]')).toBeNull();
  expect(
    document.querySelector<HTMLInputElement>('input[type="password"]')
      ?.placeholder,
  ).toBe("输入 API 令牌");
  click("高级连接设置");
  expect(
    document.querySelector<HTMLInputElement>('.jmap-fields input[type="url"]')
      ?.value,
  ).toBe("https://api.fastmail.com/jmap/session");
});

it("通用 JMAP 切换 Basic 后提供命名字段并在端点无效时禁止提交", () => {
  act(() => root.render(<ProviderGuideModal provider="jmap" />));
  const select = document.querySelector<HTMLButtonElement>(
    'button[aria-label="登录方式"]',
  );
  expect(select).not.toBeNull();
  act(() => select?.click());
  const basic = Array.from(
    document.querySelectorAll<HTMLElement>('[role="option"]'),
  ).find((el) => el.textContent?.includes("Basic Auth"));
  expect(basic).toBeDefined();
  act(() => basic?.click());
  expect(
    document.querySelector('input[autocomplete="username"]')?.closest("label")
      ?.textContent,
  ).toContain("用户名");
  expect(
    document
      .querySelector('input[type="password"]')
      ?.getAttribute("aria-label"),
  ).toBe("密码");
  expect(
    document.querySelector<HTMLInputElement>('input[type="password"]')
      ?.placeholder,
  ).toBe("输入密码");
  input('input[type="email"]', "user@example.test");
  input('input[autocomplete="username"]', "my-user");
  input('input[type="password"]', "sample-password");
  input('input[type="url"]', "http://mail.example.test");
  const submit = document.querySelector<HTMLButtonElement>(".pcm-btn-connect");
  expect(submit?.disabled).toBe(true);
  expect(
    document.querySelector('input[type="url"]')?.getAttribute("aria-invalid"),
  ).toBe("true");
  input('input[type="url"]', "");
  expect(submit?.disabled).toBe(false);
  act(() => submit?.click());
  expect(startCredentialConnect.mock.calls[0]?.[0].req).toMatchObject({
    protocol: "jmap",
    authMode: "basic",
    username: "my-user",
    jmapSessionUrl: "",
  });
});
