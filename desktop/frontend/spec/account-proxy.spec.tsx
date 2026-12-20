import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { AccountProxyCard } from "../src/components/settings/AccountProxyCard";
import { setCurrentLanguage } from "../src/i18n";
import { parsePastedProxyEndpoint } from "../src/services/accountProxyApi";
import {
  classifyFailedImageKind,
  isTrackingPixelImgTag,
} from "../src/components/mail/reader/trackingPixelGuard";

const { getProxy, saveProxy, testProxy, testDraft, retrySync } = vi.hoisted(
  () => ({
    getProxy: vi.fn(),
    saveProxy: vi.fn(),
    testProxy: vi.fn(),
    testDraft: vi.fn(),
    retrySync: vi.fn(),
  }),
);

vi.mock("../bindings/omnimail/services/accountservice", () => ({
  GetAccountProxy: getProxy,
  SetAccountProxy: saveProxy,
  TestAccountProxy: testProxy,
  TestProxyDraft: testDraft,
  ReconnectSync: retrySync,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

function setNativeInputValue(input: HTMLInputElement, next: string) {
  Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    "value",
  )?.set?.call(input, next);
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

it("粘贴带账密代理字符串自动拆解协议/主机/鉴权，测试临时配置不落盘，切换三态保留草稿", async () => {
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
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  const proxy = {
    mode: "custom",
    protocol: "socks5",
    address: "127.0.0.1:1080",
  };
  getProxy.mockResolvedValue(proxy);
  testProxy.mockResolvedValue({ ok: true, summary: "邮箱服务可达", steps: [] });
  try {
    await act(async () =>
      root.render(
        <AccountProxyCard account={{ id: "fixture-a", status: "connected" }} />,
      ),
    );
    const input = host.querySelector("input")!;
    expect(input.value).toBe(proxy.address);

    await act(async () => {
      setNativeInputValue(input, "http://alice:sec_88@192.0.2.10:8080");
    });
    expect(input.value).toBe("192.0.2.10:8080");

    const testBtn = [...host.querySelectorAll("button")].find(
      (node) => node.textContent === "测试连通性",
    )!;
    await act(async () => testBtn.click());
    expect(testProxy).toHaveBeenCalledExactlyOnceWith("fixture-a", {
      mode: "custom",
      protocol: "http",
      address: "192.0.2.10:8080",
      username: "alice",
      password: "sec_88",
      clearPassword: false,
    });
    expect(saveProxy).not.toHaveBeenCalled();
    expect(host.textContent).toContain("邮箱服务可达");

    // 切换到「强制直连」再切回「专用代理」，原填写地址不丢失
    const directRadio = [...host.querySelectorAll('button[role="radio"]')].find(
      (b) => b.textContent?.includes("强制直连"),
    )!;
    const customRadio = [...host.querySelectorAll('button[role="radio"]')].find(
      (b) => b.textContent?.includes("专用代理"),
    )!;
    await act(async () => directRadio.click());
    expect(host.textContent).toContain(
      "此邮箱将直接连接服务器，忽略系统和工作空间的代理设置",
    );
    await act(async () => customRadio.click());
    expect(host.querySelector("input")!.value).toBe("192.0.2.10:8080");
  } finally {
    await act(async () => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  }
});

it("受控转发外链图片路径正确识别为远程图片与追踪信标", () => {
  expect(
    parsePastedProxyEndpoint("socks5h://u1:p1@proxy.example.com:1080"),
  ).toEqual({
    mode: "custom",
    protocol: "socks5",
    address: "proxy.example.com:1080",
    username: "u1",
    password: "p1",
    clearPassword: false,
  });

  const img = document.createElement("img");
  img.setAttribute(
    "src",
    "/omnimail-remote-image/m1/aHR0cHM6Ly9jZG4uZXhhbXBsZS5jb20vYS5wbmc/a.png",
  );
  img.setAttribute("data-omnimail-remote-src", "https://cdn.example.com/a.png");
  expect(classifyFailedImageKind(img)).toBe("remote");

  expect(
    isTrackingPixelImgTag(
      `<img src="/omnimail-remote-image/m1/xxx/pixel.gif" data-omnimail-remote-src="https://track.example.com/pixel.gif">`,
      "/omnimail-remote-image/m1/xxx/pixel.gif",
    ),
  ).toBe(true);
});
