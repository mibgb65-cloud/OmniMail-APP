import type { EmailAccountDTO } from "../../bindings/omnimail/internal/accounts/models";
import type { ConnectionTestReport } from "../../bindings/omnimail/internal/mailproto/models";

export type { ConnectionTestReport };

export type OAuthFailurePhase = "config" | "browser_auth" | "probe" | "vault";

export type OAuthActionKind =
  | ""
  | "configure_client_id"
  | "configure_proxy"
  | "outlook_enable_imap"
  | "outlook_confirm_mailbox"
  | "outlook_manage_alias"
  | "gmail_enable_imap";

export interface AccountOAuthProgressEvent {
  flowId: string;
  provider?: string;
  phase: "exchanging" | "verifying" | string;
  email?: string;
  displayName?: string;
}

export interface AccountOAuthResultEvent {
  flowId: string;
  provider?: string;
  ok: boolean;
  email?: string;
  displayName?: string;
  failurePhase?: OAuthFailurePhase;
  actionKind?: OAuthActionKind;
  report?: ConnectionTestReport | null;
  account?:
    | EmailAccountDTO
    | { id: string; name: string; email: string; provider?: string };
  errorCode?: string;
  errorMessage?: string;
}
