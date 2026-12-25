import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useDesktopRuntimeEvents } from "../src/state/desktopActions";
import { useFullSyncStore } from "../src/state/useFullSyncStore";
import type { FullSyncState } from "../src/types/fullSync";

const runtimeMock = vi.hoisted(() => {
  const listeners = new Map<string, Array<(ev: { data: unknown }) => void>>();
  const unsubCount = { value: 0 };
  const on = vi.fn((event: string, cb: (ev: { data: unknown }) => void) => {
    const arr = listeners.get(event) ?? [];
    arr.push(cb);
    listeners.set(event, arr);
    return () => {
      unsubCount.value += 1;
      const cur = listeners.get(event) ?? [];
      listeners.set(
        event,
        cur.filter((fn) => fn !== cb),
      );
    };
  });
  return { listeners, unsubCount, on };
});

const accountApiMock = vi.hoisted(() => ({
  getFullSyncStates: vi.fn<() => Promise<FullSyncState[]>>(async () => []),
  startFullHistorySync: vi.fn(async () => []),
  pauseFullHistorySync: vi.fn(async () => []),
  cancelFullHistorySync: vi.fn(async () => []),
}));

vi.mock("@wailsio/runtime", () => ({ Events: { On: runtimeMock.on } }));
vi.mock("../src/state/storageHelpers", () => ({
  isWailsDesktop: () => true,
  parseMailtoUrl: () => ({ to: [], subject: "", body: "" }),
}));
vi.mock("../src/services/backendClient", () => ({
  accountApi: accountApiMock,
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

function makeSync(patch: Partial<FullSyncState> = {}): FullSyncState {
  return {
    accountId: "acc-qq",
    state: "running",
    includeJunk: false,
    currentFolder: "inbox",
    fetchedCount: 10,
    localSynced: 146,
    remoteTotal: 272,
    remainingMailboxes: 2,
    updatedAt: 2000,
    ...patch,
  };
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  runtimeMock.listeners.clear();
  runtimeMock.unsubCount.value = 0;
  accountApiMock.getFullSyncStates.mockResolvedValue([]);
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  vi.useRealTimers();
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("useDesktopRuntimeEvents 重渲染时不重复解绑重订并始终触发最新回调", () => {
  const received: Array<{ tag: string; payload: unknown }> = [];
  function Harness({ tag }: { tag: string }) {
    useDesktopRuntimeEvents({
      onTrayCompose: vi.fn(),
      onTraySwitchProfile: (payload) => received.push({ tag, payload }),
      onTraySyncAll: vi.fn(),
      onOpenExternalFile: vi.fn(),
      onProfileSwitched: vi.fn(),
      onAccountStatus: vi.fn(),
      onSyncProgress: vi.fn(),
      onFullSyncProgress: (p) => received.push({ tag, payload: p }),
      onMailDelta: (d) => received.push({ tag, payload: d }),
    });
    return null;
  }

  act(() => root.render(<Harness tag="v1" />));
  const initialCalls = runtimeMock.on.mock.calls.length;
  expect(initialCalls).toBeGreaterThan(0);
  act(() => root.render(<Harness tag="v2" />));
  act(() => root.render(<Harness tag="v3" />));
  expect(runtimeMock.on).toHaveBeenCalledTimes(initialCalls);
  expect(runtimeMock.unsubCount.value).toBe(0);

  const deltaFns = runtimeMock.listeners.get("omnimail:mail:delta") ?? [];
  const fullFns =
    runtimeMock.listeners.get("omnimail:sync:full-progress") ?? [];
  act(() => {
    deltaFns.forEach((fn) =>
      fn({
        data: {
          accountId: "acc-qq",
          addedIds: ["m-new"],
          historyFolders: ["inbox", "invalid-folder"],
        },
      }),
    );
    fullFns.forEach((fn) =>
      fn({
        data: makeSync({ currentFolderSynced: 120, currentFolderTotal: 120 }),
      }),
    );
  });

  expect(received[0]).toEqual({
    tag: "v3",
    payload: {
      accountId: "acc-qq",
      addedIds: ["m-new"],
      hasNormalDelta: true,
      historyFolders: ["inbox"],
    },
  });
  expect(received[1].tag).toBe("v3");
  const intent = runtimeMock.listeners.get("omnimail:desktop:intent")?.[0];
  for (const payload of [42, null, " ", " other "]) {
    intent?.({ data: { type: "switch-profile", payload } });
  }
  expect(received.slice(2)).toEqual([{ tag: "v3", payload: "other" }]);
});

it("useFullSyncStore 拒绝旧快照回退、支持运行态 4s 单飞对账收敛及切空间丢弃在途请求", async () => {
  vi.useFakeTimers();
  let store!: ReturnType<typeof useFullSyncStore>;
  const pushToast = vi.fn();
  function StoreHarness({ profileId }: { profileId: string }) {
    store = useFullSyncStore(profileId, 1, pushToast);
    return null;
  }

  accountApiMock.getFullSyncStates.mockResolvedValueOnce([
    makeSync({ state: "running", updatedAt: 2000 }),
  ]);
  await act(async () => root.render(<StoreHarness profileId="prof-1" />));
  expect(store.byAccount.get("acc-qq")?.state).toBe("running");

  // 1. 收到较新终态后，较早 running 快照不可倒退覆盖
  act(() =>
    store.upsertProgress(makeSync({ state: "completed", updatedAt: 3000 })),
  );
  accountApiMock.getFullSyncStates.mockResolvedValueOnce([
    makeSync({ state: "running", updatedAt: 2500 }),
  ]);
  await act(async () => await store.reload());
  expect(store.byAccount.get("acc-qq")?.state).toBe("completed");

  // 2. 运行态启用 4000ms 单飞对账，一旦收敛至 completed 即停掉定时器
  act(() =>
    store.upsertProgress(makeSync({ state: "running", updatedAt: 4000 })),
  );
  accountApiMock.getFullSyncStates.mockResolvedValueOnce([
    makeSync({ state: "completed", updatedAt: 5000, localSynced: 200 }),
  ]);
  const beforePoll = accountApiMock.getFullSyncStates.mock.calls.length;
  await act(async () => await vi.advanceTimersByTimeAsync(4000));
  expect(accountApiMock.getFullSyncStates).toHaveBeenCalledTimes(
    beforePoll + 1,
  );
  expect(store.byAccount.get("acc-qq")?.state).toBe("completed");
  await act(async () => await vi.advanceTimersByTimeAsync(12000));
  expect(accountApiMock.getFullSyncStates).toHaveBeenCalledTimes(
    beforePoll + 1,
  );

  // 3. 切空间前发出的在途请求晚到时被代次守卫丢弃
  let resolveSlow!: (list: FullSyncState[]) => void;
  accountApiMock.getFullSyncStates.mockImplementationOnce(
    () => new Promise<FullSyncState[]>((r) => (resolveSlow = r)),
  );
  const inFlight = store.reload();
  act(() => store.resetForSwitch());
  await act(async () => {
    resolveSlow([makeSync({ state: "running", updatedAt: 9000 })]);
    await inFlight;
  });
  expect(store.byAccount.size).toBe(0);
});
