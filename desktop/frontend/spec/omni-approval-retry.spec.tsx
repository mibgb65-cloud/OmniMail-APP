import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { setCurrentLanguage, t } from "../src/i18n";
import { OmniReplyCard } from "../src/components/ai/omni/OmniReplyCard";
import { installResizeObserverStub } from "../src/components/ai/agentCopilotTestFixture";

const mocks = vi.hoisted(() => ({ action: vi.fn(), focus: vi.fn() }));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  OmniReplyAction: mocks.action,
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { activeProfileId: "work" },
    toastStore: { pushToast: vi.fn() },
    composeStore: {},
    mailStore: {},
    mcpStore: { setFocusedApprovalId: mocks.focus },
  }),
}));

it.each(["expired", "rejected"])(
  "审批 %s 后用户可重新申请，进入新审批面板",
  async (state) => {
    installResizeObserverStub();
    setCurrentLanguage("zh-CN");
    const reply = { ref: "M1", mailId: "m1", body: "答复", draftId: "d1" };
    const renewed = { ...reply, state: "pending_approval", approvalId: "new" };
    let current = { ...reply, state, approvalId: "old" };
    mocks.action.mockImplementation(async (_profile, _turn, _ref, action) => {
      if (action === "send") current = renewed;
      return current;
    });
    const host = document.createElement("div");
    const root = createRoot(host);
    try {
      await act(async () =>
        root.render(<OmniReplyCard reply={reply} turnId="a1" />),
      );
      const button = Array.from(host.querySelectorAll("button")).find(
        (b) => b.textContent === "重新申请发送",
      );
      expect(button).toBeDefined();
      await act(async () => button!.click());
      expect(mocks.action).toHaveBeenCalledWith(
        "work",
        "a1",
        "M1",
        "send",
        "答复",
      );
      expect(mocks.focus).toHaveBeenLastCalledWith("new");
      expect(host.textContent).not.toContain("重新申请发送");
    } finally {
      await act(async () => root.unmount());
    }
  },
);

it("问答记忆的说明和授权预览中英文都不标注调用次数上限", () => {
  try {
    for (const language of ["zh-CN", "en-US"] as const) {
      setCurrentLanguage(language);
      expect(
        t("settings.aiHistoryCost") + t("settings.aiShareSameHistory"),
      ).not.toMatch(/最多|额外调用一次|one extra model request/i);
    }
  } finally {
    setCurrentLanguage("zh-CN");
  }
});
