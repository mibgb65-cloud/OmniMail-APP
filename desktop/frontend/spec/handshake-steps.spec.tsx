import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it } from "vitest";
import { HandshakeSteps } from "../src/components/common/HandshakeSteps";
import { setCurrentLanguage } from "../src/i18n";

it("IMAP 失败时同时展示排查建议和独立的服务端响应，SMTP 保持待验证", async () => {
  const previous = Reflect.get(globalThis, "IS_REACT_ACT_ENVIRONMENT");
  Reflect.set(globalThis, "IS_REACT_ACT_ENVIRONMENT", true);
  setCurrentLanguage("zh-CN");
  const mount = document.createElement("div");
  const root = createRoot(mount);
  const detail = "imap: NO [AUTHENTICATIONFAILED] AUTHENTICATE failed.";
  const suggestion = "若尚未开启 IMAP，请检查 Outlook 网页端设置。";
  try {
    await act(async () => {
      root.render(
        <HandshakeSteps
          running={false}
          report={{
            ok: false,
            summary: suggestion,
            steps: [
              {
                stage: "dns",
                label: "DNS",
                ok: true,
                detail: "",
                durationMs: 1,
              },
              {
                stage: "tls",
                label: "TLS",
                ok: true,
                detail: "",
                durationMs: 1,
              },
              {
                stage: "imap",
                label: "IMAP",
                ok: false,
                detail,
                suggestion,
                durationMs: 1,
              },
              {
                stage: "smtp",
                label: "SMTP",
                ok: false,
                detail: "",
                durationMs: 0,
              },
            ],
          }}
        />,
      );
    });
    const failed = mount.querySelector('.handshake-step[data-phase="failed"]');
    expect(failed?.textContent).toContain(suggestion);
    expect(failed?.querySelector(".handshake-step-detail")?.textContent).toBe(
      `诊断详情： ${detail}`,
    );
    expect(
      mount.querySelector('[data-phase="pending"]')?.textContent,
    ).toContain("SMTP");
  } finally {
    await act(async () => root.unmount());
    Reflect.set(globalThis, "IS_REACT_ACT_ENVIRONMENT", previous);
  }
});
