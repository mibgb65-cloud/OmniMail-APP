import { act, StrictMode } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { AiScheduleSuggestionCard } from "../src/components/calendar/AiScheduleSuggestionCard";
import { setCurrentLanguage } from "../src/i18n";
import { installResizeObserverStub } from "../src/components/ai/agentCopilotTestFixture";

const api = vi.hoisted(() => ({
  cached: vi.fn(),
  extract: vi.fn(),
  toast: vi.fn(),
}));
let profile = "one";
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../bindings/omnimail/services/aiservice", () => ({
  GetCachedCalendarSuggestion: api.cached,
  ExtractCalendarSuggestion: api.extract,
}));
vi.mock("../bindings/omnimail/services/mailservice", () => ({
  ListCalendarEvents: async () => [],
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { activeProfileId: profile, settings: { aiEnabled: true } },
    toastStore: { pushToast: api.toast },
  }),
}));
let root: Root;
const result = {
  saved: false,
  conflict: false,
  event: {
    enabled: true,
    title: "日程缓存",
    startAtMs: 1800000000000,
    endAtMs: 1800003600000,
    timezone: "Asia/Shanghai",
    location: "",
    meetingLink: "",
  },
};
const render = (id = "cache-mail", strict = false) =>
  act(async () =>
    root.render(
      strict ? (
        <StrictMode>
          <AiScheduleSuggestionCard mailId={id} showIdleTrigger={false} />
        </StrictMode>
      ) : (
        <AiScheduleSuggestionCard mailId={id} showIdleTrigger={false} />
      ),
    ),
  );
beforeEach(() => {
  installResizeObserverStub();
  vi.resetAllMocks();
  setCurrentLanguage("zh-CN");
  api.cached.mockResolvedValue(null);
  api.extract.mockRejectedValue(Error("ERR_AI_CONSENT_REQUIRED"));
  profile = "one";
  document.body.innerHTML = "<div id='root'></div>";
  root = createRoot(document.getElementById("root")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
});

it("严格模式重复挂载只查询本地缓存，空结果无需确认也不触发提取", async () => {
  await render("cache-mail", true);
  expect(api.cached).toHaveBeenCalledWith("cache-mail", expect.any(String));
  expect(api.extract).not.toHaveBeenCalled();
  expect(api.toast).not.toHaveBeenCalled();
  expect(document.querySelector(".cal-suggestion")).toBeNull();
});

it("切换邮件和工作空间时清空旧结果，丢弃旧空间晚到的缓存", async () => {
  api.cached.mockResolvedValueOnce(result);
  await render("first");
  expect(document.querySelector(".cal-suggestion")?.textContent).toContain(
    "日程缓存",
  );
  let resolveOld!: (value: unknown) => void;
  api.cached.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveOld = resolve;
    }),
  );
  await render("next");
  expect(document.querySelector(".cal-suggestion")).toBeNull();
  profile = "two";
  await render("next");
  await act(async () => resolveOld(result));
  expect(document.querySelector(".cal-suggestion")).toBeNull();
  expect(api.extract).not.toHaveBeenCalled();
  expect(api.toast).not.toHaveBeenCalled();
});
