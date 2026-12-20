import { act, useState } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { useContactSyncEvents } from "../src/state/useContactSyncEvents";
import { useGroupDirectory } from "../src/state/useGroupDirectory";
import type { ContactItem } from "../src/types/workspace";

const api = vi.hoisted(() => ({
  listContactsForProfile: vi.fn(),
  listGroupNames: vi.fn(),
  listen: vi.fn(),
}));
vi.mock("@wailsio/runtime", () => ({ Events: { On: api.listen } }));
vi.mock("../src/services/contactGroups", () => api);
vi.mock("../src/services/backendClient", () => ({ contactApi: api }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

function Directory({
  profile,
  locked = false,
}: {
  profile: string;
  locked?: boolean;
}) {
  const [people, setPeople] = useState<ContactItem[]>([]);
  const groups = useGroupDirectory(profile, locked);
  useContactSyncEvents(profile, locked, setPeople, groups);
  return (
    <div>
      {people[0]?.name} {groups.contactGroupNames.join(",")}
    </div>
  );
}

it("同步后刷新联系人与分组，切换工作空间或锁定后丢弃迟到的结果", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const el = document.createElement("div");
  const root = createRoot(el);
  const off = vi.fn();
  api.listen.mockReturnValue(off);
  api.listGroupNames.mockResolvedValue([]);
  function emit(profileId: string, changed = true) {
    const handler = api.listen.mock.calls.at(-1)![1];
    handler({ data: { profileId, changed } });
  }
  try {
    await act(async () => root.render(<Directory profile="a" />));
    await act(async () => {
      emit("b");
      emit("a", false);
    });
    expect(api.listContactsForProfile).not.toHaveBeenCalled();
    api.listContactsForProfile.mockResolvedValueOnce([{ name: "成员" }]);
    api.listGroupNames.mockResolvedValueOnce(["项目组"]);
    await act(async () => emit("a"));
    expect(el.textContent).toBe("成员 项目组");
    let resolve!: (rows: unknown[]) => void;
    api.listContactsForProfile.mockReturnValueOnce(
      new Promise((done) => {
        resolve = done;
      }),
    );
    await act(async () => emit("a"));
    await act(async () => root.render(<Directory profile="b" />));
    await act(async () => resolve([{ name: "迟到的成员" }]));
    expect(el.textContent).not.toContain("迟到");
    expect(el.textContent).not.toContain("项目组");
    await act(async () => root.render(<Directory profile="b" locked />));
    expect(off).toHaveBeenCalledTimes(2);
  } finally {
    await act(async () => root.unmount());
    vi.unstubAllGlobals();
  }
});
