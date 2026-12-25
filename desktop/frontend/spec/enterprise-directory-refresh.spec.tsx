import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useDirectory } from "../src/components/contacts/enterprise/useDirectory";
import { setCurrentLanguage } from "../src/i18n";

const api = vi.hoisted(() => ({ load: vi.fn(), sync: vi.fn() }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace: { activeProfileId: "p" } }),
}));
vi.mock("../src/services/enterpriseDirectory", () => ({
  enterpriseDirectory: api,
}));

const cache = {
  members: [{ name: "甲", blocked: false }],
  updatedAt: Date.now(),
  revision: 1,
};
let root: Root;
let state: ReturnType<typeof useDirectory>;
function Directory({ id }: { id: string }) {
  state = useDirectory(id);
  return null;
}

beforeEach(() => {
  vi.resetAllMocks();
  setCurrentLanguage("zh-CN");
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  root = createRoot(document.createElement("div"));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});

it("缓存新鲜时不联网，过期后自动同步，失败保留缓存并清除错误", async () => {
  api.load.mockResolvedValue(cache);
  await act(async () => root.render(<Directory id="a" />));
  expect(api.sync).not.toHaveBeenCalled();
  expect(state.busy).toBe(false);
  const stale = { ...cache, updatedAt: 1 };
  api.load.mockResolvedValue(stale);
  api.sync
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValueOnce(cache);
  await act(async () => state.refresh());
  expect(api.sync).toHaveBeenLastCalledWith("p", "a", true);
  expect(state.error).toContain("offline");
  expect(state.directory).toEqual(stale);
  await act(async () => state.refresh());
  expect(state.error).toBe("");
  expect(state.directory).toEqual(cache);
});

it("空名单或过期缓存打开时自动同步，切换邮箱后忽略迟到的结果", async () => {
  let resolveSync!: (value: unknown) => void;
  api.sync.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveSync = resolve;
    }),
  );
  api.load.mockResolvedValueOnce({ members: [], updatedAt: 0, revision: 0 });
  await act(async () => root.render(<Directory id="a" />));
  expect(api.sync).toHaveBeenCalledWith("p", "a", false);
  expect(state.busy).toBe(true);
  const other = {
    members: [{ name: "乙", blocked: false }],
    updatedAt: Date.now(),
    revision: 2,
  };
  api.load.mockResolvedValueOnce(other);
  await act(async () => root.render(<Directory id="b" />));
  await act(async () => resolveSync(cache));
  expect(state.directory).toEqual(other);
  expect(state.busy).toBe(false);
  expect(api.sync).toHaveBeenCalledTimes(1);
});
