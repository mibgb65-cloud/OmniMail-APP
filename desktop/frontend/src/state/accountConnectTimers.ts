import {
  DONE_AUTO_DISMISS_MS,
  HANDSHAKE_STEP_INTERVAL_MS,
  TASK_EXIT_MS,
} from "./accountConnectTasks.ts";

type TimerHandle = ReturnType<typeof setTimeout>;
type IntervalHandle = ReturnType<typeof setInterval>;

interface AutoDismissEntry {
  timer: TimerHandle | null;
  remaining: number;
  start: number;
}

export function createConnectTimerBag() {
  const stepTimers = new Map<string, IntervalHandle>();
  const doneTimers = new Map<string, AutoDismissEntry>();
  const exitTimers = new Map<string, TimerHandle>();

  const clearStep = (id: string) => {
    const step = stepTimers.get(id);
    if (step) clearInterval(step);
    stepTimers.delete(id);
  };

  const clearDone = (id: string) => {
    const done = doneTimers.get(id);
    if (done?.timer) clearTimeout(done.timer);
    doneTimers.delete(id);
  };

  const clearExit = (id: string) => {
    const exit = exitTimers.get(id);
    if (exit) clearTimeout(exit);
    exitTimers.delete(id);
  };

  return {
    clearStep,
    clearDone,
    clearAllForTask(id: string) {
      clearStep(id);
      clearDone(id);
      clearExit(id);
    },
    clearAll() {
      for (const id of [
        ...stepTimers.keys(),
        ...doneTimers.keys(),
        ...exitTimers.keys(),
      ]) {
        clearStep(id);
        clearDone(id);
        clearExit(id);
      }
    },
    startStep(id: string, onTick: () => void) {
      clearStep(id);
      stepTimers.set(id, setInterval(onTick, HANDSHAKE_STEP_INTERVAL_MS));
    },
    scheduleDone(id: string, onExpire: () => void, ms = DONE_AUTO_DISMISS_MS) {
      clearDone(id);
      const timer = setTimeout(onExpire, ms);
      doneTimers.set(id, { timer, remaining: ms, start: Date.now() });
    },
    pauseDone(id: string): boolean {
      const entry = doneTimers.get(id);
      if (!entry?.timer) return false;
      clearTimeout(entry.timer);
      entry.timer = null;
      entry.remaining = Math.max(
        100,
        entry.remaining - (Date.now() - entry.start),
      );
      return true;
    },
    resumeDone(id: string, onExpire: () => void): boolean {
      const entry = doneTimers.get(id);
      if (!entry || entry.timer) return false;
      entry.start = Date.now();
      entry.timer = setTimeout(onExpire, entry.remaining);
      return true;
    },
    scheduleExit(id: string, onRemove: () => void) {
      clearExit(id);
      exitTimers.set(id, setTimeout(onRemove, TASK_EXIT_MS));
    },
  };
}
