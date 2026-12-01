import { formatLocalizedTime } from "../i18n/index.ts";
import { parseJmapPushState, type EmailAccount } from "../types/account.ts";
import type { LanguageCode } from "../types/settings.ts";

export interface AccountStatusEvent {
  accountId: string;
  status?: string;
  lastError?: string;
  pushState?: string;
  lastPushAt?: number;
}

export function normalizeAccountRuntimeStatus(
  raw?: string,
): EmailAccount["status"] {
  return raw === "syncing" || raw === "auth-expired" || raw === "error"
    ? raw
    : "connected";
}

export function buildAccountStatusPatch(
  payload: AccountStatusEvent,
  lang: LanguageCode,
): Partial<EmailAccount> {
  const jmapPushState = parseJmapPushState(payload.pushState);
  const push = jmapPushState
    ? {
        jmapPushState,
        ...(payload.lastPushAt ? { lastPushAt: payload.lastPushAt } : {}),
      }
    : {};
  if (!payload.status) return push;
  const status = normalizeAccountRuntimeStatus(payload.status);
  if (status === "syncing") return { ...push, status };
  return {
    ...push,
    status,
    lastError: status === "connected" ? "" : (payload.lastError ?? "").trim(),
    lastSyncedAt: formatLocalizedTime("刚刚", lang),
  };
}

export function applyAccountStatusToList(
  accounts: readonly EmailAccount[],
  payload: AccountStatusEvent,
  lang: LanguageCode,
): EmailAccount[] {
  const patch = buildAccountStatusPatch(payload, lang);
  return accounts.map((acc) =>
    acc.id === payload.accountId ? { ...acc, ...patch } : acc,
  );
}
