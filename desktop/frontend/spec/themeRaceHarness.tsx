import { act, useEffect, useRef, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { vi } from "vitest";
import type { AppSettings } from "../src/types/settings";
import { cancelThemeTransition } from "../src/state/themeTransition";
import { useWorkspaceThemeSettings } from "../src/state/useWorkspaceTheme";

export type ThemeRaceApi = ReturnType<typeof useWorkspaceThemeSettings>;

export type Deferred = {
  promise: Promise<void>;
  resolve: () => void;
  reject: (reason?: unknown) => void;
};

function makeDeferred(): Deferred {
  let resolve!: () => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<void>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

export interface StartCall {
  cb: () => void;
  ready: Deferred;
  finished: Deferred;
  handle: {
    ready: Promise<void>;
    finished: Promise<void>;
    skipTransition: ReturnType<typeof vi.fn>;
  };
}

export interface ThemeRaceEnv {
  startCalls: StartCall[];
  animateMock: ReturnType<typeof vi.fn>;
  mediaListeners: Map<string, Set<(event: MediaQueryListEvent) => void>>;
  settings: () => AppSettings;
  update: (patch: Partial<AppSettings>) => void;
  api: () => ThemeRaceApi | undefined;
  render: (profileId: string, initial: AppSettings) => Promise<void>;
  setSystemDark: (value: boolean) => void;
  cleanup: () => Promise<void>;
}

export function createThemeRaceEnv(
  updateMock: ReturnType<typeof vi.fn>,
): ThemeRaceEnv {
  cancelThemeTransition();
  vi.useFakeTimers();
  updateMock.mockClear();
  const startCalls: StartCall[] = [];
  const mediaListeners = new Map<
    string,
    Set<(event: MediaQueryListEvent) => void>
  >();
  let systemDark = false;
  let settingsRef: AppSettings = {} as AppSettings;
  let updateRef: ((patch: Partial<AppSettings>) => void) | undefined;
  let apiRef: ThemeRaceApi | undefined;
  let root: Root | undefined;

  document.body.innerHTML = "<div id='mount'></div>";
  document.documentElement.setAttribute("data-theme", "light");
  document.documentElement.style.colorScheme = "light";
  document.documentElement.removeAttribute("data-vt-switching");
  document.documentElement.removeAttribute("data-theme-sync");
  Object.defineProperty(document, "visibilityState", {
    value: "visible",
    configurable: true,
  });
  window.matchMedia = vi.fn((query: string) => ({
    get matches() {
      return query.includes("prefers-color-scheme: dark") ? systemDark : false;
    },
    media: query,
    onchange: null,
    addEventListener: (
      _type: string,
      listener: (event: MediaQueryListEvent) => void,
    ) => {
      if (!mediaListeners.has(query)) mediaListeners.set(query, new Set());
      mediaListeners.get(query)!.add(listener);
    },
    removeEventListener: (
      _type: string,
      listener: (event: MediaQueryListEvent) => void,
    ) => {
      mediaListeners.get(query)?.delete(listener);
    },
    addListener: () => {},
    removeListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia;

  (
    document as unknown as { startViewTransition: unknown }
  ).startViewTransition = vi.fn((cb: () => void) => {
    const ready = makeDeferred();
    const finished = makeDeferred();
    const skipTransition = vi.fn();
    const handle = {
      ready: ready.promise,
      finished: finished.promise,
      skipTransition,
    };
    startCalls.push({ cb, ready, finished, handle });
    cb();
    return handle;
  });

  const animateMock = vi.fn(() => ({
    cancel: vi.fn(),
    reverse: vi.fn(),
    play: vi.fn(),
    playState: "running",
    currentTime: 0,
    onfinish: null as null | (() => void),
  }));
  (document.documentElement as unknown as { animate: unknown }).animate =
    animateMock;

  function Harness({
    profileId,
    initial,
  }: {
    profileId: string;
    initial: AppSettings;
  }) {
    const [settings, setSettings] = useState(initial);
    const previous = useRef(profileId);
    useEffect(() => {
      if (previous.current !== profileId) {
        previous.current = profileId;
        setSettings(initial);
      }
    }, [initial, profileId]);
    const api = useWorkspaceThemeSettings(settings, setSettings, profileId);
    settingsRef = settings;
    updateRef = api.updateSettings;
    apiRef = api;
    return null;
  }

  root = createRoot(document.getElementById("mount")!);

  return {
    startCalls,
    animateMock,
    mediaListeners,
    settings: () => settingsRef,
    update: (patch) => updateRef?.(patch),
    api: () => apiRef,
    render: async (profileId, initial) => {
      await act(async () => {
        root!.render(<Harness profileId={profileId} initial={initial} />);
      });
    },
    setSystemDark: (value) => {
      systemDark = value;
    },
    cleanup: async () => {
      await act(async () => root?.unmount());
      root = undefined;
      cancelThemeTransition();
      delete (document as unknown as { startViewTransition?: unknown })
        .startViewTransition;
      vi.useRealTimers();
    },
  };
}
