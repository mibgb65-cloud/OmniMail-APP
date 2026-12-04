export const networkProxy = {
  accountTitle: "Account network and proxy",
  accountScope:
    "Applies only to this mailbox’s protocol connections and remote image forwarding.",
  accountInherit: "Workspace default",
  accountCustom: "Dedicated proxy",
  accountOff: "Direct connection",
  accountCustomHint:
    "Fails closed without direct fallback if unreachable. Paste socks5://user:pass@host:port to auto-fill; remote mail images also route via this proxy.",
  accountOffHint:
    "Bypasses workspace and system proxies to connect directly, ideal for domestic or intranet mail servers.",
  accountInheritHint:
    "Follows the global proxy policy configured in Settings → Sync & Network.",
  accountCopyLabel: "Reuse proxy from another account",
  accountCopyPlaceholder: "Select an account with a dedicated proxy…",
  accountAuthToggle: "Proxy authentication (optional)",
  accountUsername: "Proxy username",
  accountUsernamePlaceholder: "e.g. user_us_01 (leave blank if none)",
  accountPassword: "Proxy password",
  accountPasswordPlaceholder: "Enter proxy password (encrypted in local vault)",
  accountPasswordSavedPlaceholder: "Encrypted in vault · Leave blank to keep",
  accountPasswordSavedPill: "Encrypted",
  accountClearPassword: "Clear saved password",
  accountPasswordClearedHint:
    "The saved proxy password will be removed when you save.",
  accountUserRequiredForPass:
    "Enter a proxy username when setting a proxy password.",
  accountOAuthHint:
    "The sign-in page uses your browser’s network settings. OmniMail pre-checks dedicated proxy reachability before opening the browser, and routes token exchange, sync, and remote images through the selected policy.",
  accountStartOAuth: "Authorize in browser",
  accountOAuthReadyTitle: "Ready for browser authorization",
  accountOAuthReadyBadge: "Ready",
  accountOAuthReadyHint:
    "Review or configure this account’s proxy policy below, then click Authorize in browser to sign in.",
  accountOAuthAddress: "Email address to authorize (optional login hint)",
  accountOAuthAddressRequired:
    "Email address to authorize (required when this provider already has a dedicated-proxy account)",
  accountOAuthAddressError:
    "Enter a valid email address so OmniMail can bind the right account proxy.",
  accountPaused: "Dedicated proxy unavailable · Direct connection blocked",
  accountBadgeCustom: "Dedicated · {address}",
  accountBadgeOff: "Direct",
  accountBadgeInherit: "Workspace default",
  accountRetry: "Save & reconnect",
  accountRetryClean: "Reconnect now",
  accountRetryStarted: "Reconnecting this account in the background.",
  accountDraftTest: "Test proxy",
  accountDraftTesting: "Testing proxy…",
  configureAccountProxy: "Configure account proxy",
  title: "Network and proxy",
  scope: "IMAP/SMTP · OAuth · JMAP · AI · Updater",
  systemDetected: "System proxy detected: {address}",
  systemMissing: "No system proxy detected",
  systemUnknown: "Unable to read system proxy status",
  mode: "Proxy mode",
  system: "Use system proxy (default)",
  custom: "Custom proxy",
  off: "Direct connection",
  protocol: "Proxy protocol",
  address: "Proxy address",
  customHint:
    "External services will not connect directly if this proxy fails. Local loopback stays direct; do not include credentials in the address.",
  test: "Test connectivity",
  testing: "Testing…",
  save: "Save proxy settings",
  saving: "Saving…",
  saved: "Proxy settings saved and applied",
  testOK: "Connected · {ms} ms",
  testFailed:
    "Unable to connect via proxy. Check your network, proxy address, port, credentials, and node.",
  invalid:
    "Enter a valid proxy host and port without paths or query parameters.",
  saveFailed: "Unable to save proxy settings. Please try again.",
  desktopOnly: "Test actual network connectivity in the desktop app.",
  configure: "Configure proxy",
  useOAuth: "Use OAuth (HTTPS 443)",
  gmailLane: "HTTPS 443 · Gmail API",
  gmailDescription:
    "Sending uses HTTPS 443 automatically; no extra SMTP port setup is needed.",
};
