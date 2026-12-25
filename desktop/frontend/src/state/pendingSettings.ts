import type { AppSettings } from "../types/settings";

type Patch = Partial<AppSettings>;
interface PendingSettings {
  patch: Patch;
  write: (changes: Patch) => Promise<void>;
}

interface SettingsSession {
  profileId: string;
  locked: boolean;
  pending?: PendingSettings;
  writing?: Promise<void>;
}

let timer = 0;
let active: SettingsSession = { profileId: "", locked: false };

export function setActiveSettingsProfile(profileId: string, locked = false) {
  if (active.profileId === profileId && active.locked === locked) return;
  // 即使解锁同一空间，也不能让旧请求继续操作新会话的队列。
  if (locked || !profileId) {
    window.clearTimeout(timer);
    timer = 0;
  }
  active = { profileId, locked };
}

export function canEditSettings(profileId: string) {
  return (
    Boolean(profileId) &&
    !active.locked &&
    (!active.profileId || active.profileId === profileId)
  );
}

export function queueSettings(patch: Patch, write: PendingSettings["write"]) {
  const session = active;
  session.pending = { patch: { ...session.pending?.patch, ...patch }, write };
  window.clearTimeout(timer);
  timer = window.setTimeout(() => {
    timer = 0;
    // 迟到的请求只允许带原空间 ID 发出，不能投递到同名的新会话。
    if (session !== active && session.profileId === active.profileId) return;
    void drain(session, false).catch(() => undefined);
  }, 220);
}

async function writeSettings(session: SettingsSession, job: PendingSettings) {
  try {
    await job.write(job.patch);
  } catch (error) {
    if (session !== active) return;
    if (session.pending) {
      session.pending.patch = { ...job.patch, ...session.pending.patch };
      return;
    }
    // 没有更新的编辑时，等待用户再次修改或切换，避免自动重试死循环。
    session.pending = job;
    throw error;
  } finally {
    session.writing = undefined;
  }
}

async function drain(session: SettingsSession, immediate: boolean) {
  do {
    if (!session.writing) {
      if (!session.pending || (!immediate && timer)) return;
      window.clearTimeout(timer);
      timer = 0;
      const job = session.pending;
      session.pending = undefined;
      session.writing = writeSettings(session, job);
    }
    await session.writing;
  } while (session === active && (session.pending || session.writing));
}

export function flushPendingSettings() {
  return drain(active, true);
}
