import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { OAuthFlowModal } from "../src/components/onboarding/OAuthFlowModal";
import { setCurrentLanguage } from "../src/i18n";

const { triggerRetry } = vi.hoisted(() => ({ triggerRetry: vi.fn() }));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ toastStore: {}, workspace: {} }),
}));

vi.mock("../src/components/onboarding/useOAuthFlowSession", () => ({
  useOAuthFlowSession: () => ({
    authUrl: "",
    stage: "incomplete",
    verifyingEmail: "original@outlook.example",
    failurePhase: "probe",
    actionKind: "outlook_confirm_mailbox",
    errorMsg: "未能建立邮箱会话",
    triggerRetry,
  }),
}));

it("微软未能建立邮箱会话时，页脚按钮提交用户确认后的主邮箱", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  setCurrentLanguage("zh-CN");
  const mount = document.createElement("div");
  document.body.append(mount);
  const root = createRoot(mount);
  try {
    await act(async () =>
      root.render(
        <OAuthFlowModal
          provider="outlook"
          stage="incomplete"
          overlay={{
            type: "oauth-flow",
            provider: "outlook",
            stage: "incomplete",
          }}
        />,
      ),
    );
    const input = document.body.querySelector<HTMLInputElement>(
      'input[name="outlookEmail"]',
    )!;
    expect(input.value).toBe("original@outlook.example");
    expect(document.body.textContent).not.toContain(
      "查看 Outlook 网页端 IMAP 设置",
    );
    const button = [
      ...document.body.querySelectorAll<HTMLButtonElement>("button"),
    ].find((element) => element.textContent?.includes("使用此邮箱重新授权"))!;
    input.value = "invalid";
    await act(async () => button.click());
    expect(triggerRetry).not.toHaveBeenCalled();
    input.value = "primary@outlook.example";
    await act(async () => button.click());
    expect(triggerRetry).toHaveBeenCalledExactlyOnceWith(
      "primary@outlook.example",
      {
        proxy: { mode: "inherit", protocol: "", address: "" },
        confirmMailbox: true,
      },
    );
  } finally {
    await act(async () => root.unmount());
    mount.remove();
    vi.unstubAllGlobals();
  }
});
