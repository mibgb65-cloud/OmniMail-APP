import type { ThemeMode } from "../types/settings";

export interface ViewTransitionHandle {
  ready: Promise<void>;
  finished: Promise<void>;
  skipTransition?: () => void;
}

export type ViewTransitionDoc = Document & {
  startViewTransition?: (cb: () => void) => ViewTransitionHandle;
};

export interface ActiveVtSession {
  vt: ViewTransitionHandle | null;
  fromTheme: ThemeMode;
  toTheme: ThemeMode;
  desiredTheme: ThemeMode;
  anim: Animation | null;
  keepAlive: Animation | null;
  guardTimer: number;
  finishGen: number;
  settled: boolean;
  onSettled: (finalTheme: ThemeMode) => void;
}

export const transitionState: {
  active: ActiveVtSession | null;
  syncCleanupTimer: number;
} = { active: null, syncCleanupTimer: 0 };

export function syncThemeDocument(theme: ThemeMode) {
  const root = document.documentElement;
  root.setAttribute("data-theme", theme);
  root.style.colorScheme = theme;
}

// 切换空间时取消旧空间尚未结束的过渡，避免其收尾阶段把旧主题写回 DOM。
export function cancelThemeTransition() {
  window.clearTimeout(transitionState.syncCleanupTimer);
  const root = document.documentElement;
  root.removeAttribute("data-theme-sync");
  const session = transitionState.active;
  if (!session) return;
  transitionState.active = null;
  session.settled = true;
  window.clearTimeout(session.guardTimer);
  try {
    session.vt?.skipTransition?.();
    session.anim?.cancel();
    session.keepAlive?.cancel();
  } catch {
    // 忽略取消过渡时的伪元素竞态
  }
  root.removeAttribute("data-vt-switching");
}

export function cleanupSession(
  session: ActiveVtSession,
  finalTheme: ThemeMode,
) {
  if (session.settled) return;
  session.settled = true;
  if (transitionState.active === session) transitionState.active = null;
  window.clearTimeout(session.guardTimer);
  try {
    session.anim?.cancel();
    session.keepAlive?.cancel();
  } catch {
    // 忽略伪元素销毁竞态
  }
  document.documentElement.removeAttribute("data-vt-switching");
  syncThemeDocument(finalTheme);
  session.onSettled(finalTheme);
}
