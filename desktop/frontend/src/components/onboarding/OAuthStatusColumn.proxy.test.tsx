import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import { OAuthStatusColumn } from "./OAuthStatusColumn";
import { proxySettingsOverlay } from "./ProxyProbeActions";

let host: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  setCurrentLanguage("zh-CN");
  host = document.createElement("div");
  document.body.appendChild(host);
  root = createRoot(host);
});
afterEach(() => {
  act(() => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

it.each(["ERR_CONN_FAILED", "ERR_PROXY_UNREACHABLE"])(
  "%s 显示代理设置入口和 SMTP 路由诊断",
  (errorCode) => {
    const leaveTo = vi.fn();
    act(() =>
      root.render(
        <OAuthStatusColumn
          provider="gmail"
          stage="incomplete"
          authUrl=""
          errorMsg=""
          failurePhase="probe"
          report={{
            ok: false,
            errorCode,
            summary: "发件失败",
            discoveredMailboxes: 0,
            steps: [
              {
                stage: "dns",
                label: "DNS",
                ok: true,
                durationMs: 1,
                detail: "",
              },
              {
                stage: "tls",
                label: "TLS",
                ok: true,
                durationMs: 1,
                detail: "",
              },
              {
                stage: "imap",
                label: "IMAP",
                ok: true,
                durationMs: 1,
                detail: "",
              },
              {
                stage: "smtp",
                label: "SMTP",
                ok: false,
                durationMs: 20,
                detail: "经代理 127.0.0.1:7890：EOF",
                suggestion: "检查节点",
              },
            ],
          }}
          onCopyLink={() => {}}
          onSwitchAppPassword={() => {}}
          onOpenOAuthSettings={() => {}}
          onConfigureProxy={() => leaveTo(proxySettingsOverlay)}
        />,
      ),
    );
    expect(host.querySelector(".handshake-step-detail")?.textContent).toMatch(
      /诊断详情.*经代理 127.0.0.1:7890/,
    );
    const target = [...host.querySelectorAll("button")].find((button) =>
      button.textContent?.includes("配置网络代理"),
    );
    expect(target).toBeDefined();
    act(() => target?.click());
    expect(leaveTo).toHaveBeenCalledExactlyOnceWith({
      type: "settings",
      tab: "sync",
      focusProxy: true,
    });
  },
);
