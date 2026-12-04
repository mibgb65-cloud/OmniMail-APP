import type { AccountProxy } from "../../bindings/omnimail/internal/config/models";
import type { ProxyTestResult } from "../../bindings/omnimail/internal/sysproxy/models";
import * as AccountService from "../../bindings/omnimail/services/accountservice";
import { isWailsDesktop } from "../state/storageHelpers";

export type { AccountProxy, ProxyTestResult };
export type AccountProxyMode = "inherit" | "custom" | "off";
export type OAuthProxyOptions = {
  accountId?: string;
  proxy?: AccountProxy;
  confirmMailbox?: boolean;
};

export const inheritedProxy: AccountProxy = {
  mode: "inherit",
  protocol: "",
  address: "",
};

export function validProxyDraft(draft: AccountProxy): boolean {
  if (draft.mode !== "custom") return true;
  if (!draft.address.trim()) return false;
  if (draft.password && !(draft.username ?? "").trim()) return false;
  return true;
}

export function sameProxyDraft(a?: AccountProxy, b?: AccountProxy): boolean {
  if (!a || !b) return false;
  const modeA = (a.mode || "inherit") as AccountProxyMode;
  const modeB = (b.mode || "inherit") as AccountProxyMode;
  if (modeA !== modeB) return false;
  if (modeA !== "custom") return true;
  return (
    (a.protocol || "http") === (b.protocol || "http") &&
    a.address.trim().toLowerCase() === b.address.trim().toLowerCase() &&
    (a.username ?? "").trim() === (b.username ?? "").trim() &&
    !a.password &&
    !b.password &&
    Boolean(a.clearPassword) === Boolean(b.clearPassword) &&
    (a.copyFromAccountId ?? "") === (b.copyFromAccountId ?? "")
  );
}

// 支持粘贴 socks5://user:pass@1.2.3.4:1080 或 http://user:pass@host:port 自动拆解填入。
export function parsePastedProxyEndpoint(
  raw: string,
  fallbackProtocol = "http",
): Partial<AccountProxy> | null {
  const trimmed = raw.trim();
  if (!trimmed.includes("://") && !trimmed.includes("@")) return null;
  const schemeCut = trimmed.indexOf("://");
  const rawScheme =
    schemeCut >= 0
      ? trimmed.slice(0, schemeCut).toLowerCase()
      : fallbackProtocol.toLowerCase();
  const protocol =
    rawScheme === "socks5" || rawScheme === "socks5h" || rawScheme === "socks"
      ? "socks5"
      : rawScheme === "https"
        ? "https"
        : rawScheme === "http"
          ? "http"
          : null;
  if (!protocol) return null;
  const rest = schemeCut >= 0 ? trimmed.slice(schemeCut + 3) : trimmed;
  try {
    const u = new URL(`http://${rest}`);
    if (!u.host || (u.pathname && u.pathname !== "/") || u.search || u.hash)
      return null;
    const patch: Partial<AccountProxy> = {
      mode: "custom",
      protocol,
      address: u.host,
    };
    if (u.username) {
      patch.username = decodeURIComponent(u.username);
    }
    if (u.password) {
      patch.password = decodeURIComponent(u.password);
      patch.clearPassword = false;
    }
    return patch;
  } catch {
    return null;
  }
}

export const accountProxyApi = {
  enabled: isWailsDesktop,
  get: AccountService.GetAccountProxy,
  save: AccountService.SetAccountProxy,
  test: AccountService.TestAccountProxy,
  testDraft: AccountService.TestProxyDraft,
  retry: AccountService.ReconnectSync,
};
