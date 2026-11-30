import type { providerConnect as zhProviderConnect } from "../zh/providerConnect.ts";

export const providerConnect = {
  connectHeading: "Connect {provider}",
  connectBadgeExisting: "Existing account",
  connectBadgeEnterprise: "Enterprise Preset · Custom Naming",
  connectSubtitleUnified:
    "Client access for an existing mailbox · Never registers third-party accounts",
  connectSubtitleEnterprise:
    "Auto-detects domain MX records; credentials stay encrypted via DPAPI in this workspace",
  summaryTlsPill: "TLS Secured · Client access only",
  summaryOAuthPill: "OAuth 2.0 · Client access only",
  prepCardTitle: "Prepare first, then connect",
  prepCardBadge: "3-step guide",
  viewOfficialGuideBtn: "View official setup guide",
  noAutoRedirectHint: "Never auto-redirects or autofills third-party logins.",
  accountNameLabel: "Account display name (shown in sidebar)",
  accountNameDefaultHint: "Blank defaults to “{defaultName}”",
  accountNamePlaceholder: "e.g. Tencent Exmail / Work Mail",
  quickNameLabel: "Quick pick:",
  mxDetectedPill: "MX Detected: {mxHost} → {provider}",
  sidebarPreviewTitle: "Live Sidebar Preview",
  sidebarPreviewHint:
    "Line 1 shows custom name or concise brand; Line 2 shows full email address.",
  namingInfoNote:
    "Display name is only used inside OmniMail (sidebar, switchers, settings) and does not affect outgoing From name.",
  secretLabelAuthCode: "Client authorization code",
  secretLabelAppPassword: "App-specific password",
  secretLabelClientPassword: "Dedicated client password",
  secretLabelSecurityPwd: "Client security password",
  secretLabelClientToken: "Dedicated client token",
  localEncryptedPill: "Local encrypted",
  secretInputPlaceholder:
    "Entered locally and encrypted — never shown in previews",
  serverConfigLabel: "Server configuration",
  serverConfigToggle:
    "Use recommended {provider} settings (IMAP/SMTP TLS) · Expand to verify",
  imapHostFieldLabel: "IMAP host",
  smtpHostFieldLabel: "SMTP host",
  handshakeDiagnosticDetail: "Diagnostic details:",
  infoBannerTitle: "Verifies incoming & outgoing mail before connecting",
  infoBannerDesc:
    "Dedicated credentials are used solely for your chosen mailbox, encrypted in your local vault, and removable anytime in Settings.",
  footerSafetyNote:
    "Provider security settings may change — refer to official documentation.",
  backToSourceBtn: "Back to providers",
  testAndConnectBtn: "Test & connect",
  manualSummaryName: "Standard IMAP / SMTP",
  manualSummaryDomains: "Enterprise / Self-hosted / Standard Mail",
  manualPrepStep1:
    "Confirm IMAP / SMTP hostnames, port numbers, and encryption mode with your mail administrator.",
  manualPrepStep2:
    "Prepare your mailbox or app password; self-signed intranet certificates can be pinned after probing.",
  manualPrepStep3:
    "Enter your work email for MX auto-detection and custom naming, then verify incoming and outgoing mail.",
  manualFooterHint:
    "Standard protocol settings are provided by your organization; rename anytime later.",
  oauthBrowserCardTitle: "Browser OAuth Sign-In",
  oauthStepBrowserLabel: "1. Open official authorization page in browser",
  oauthStepConsentLabel: "2. Confirm mail sync & offline permissions",
  oauthStepCallbackLabel: "3. Encrypt token into local vault via callback",
  oauthStatusReady: "Opened",
  oauthStatusReadyCheck: "Opened ✓",
  oauthStatusPending: "Awaiting consent",
  oauthStatusGranted: "Granted",
  oauthStatusGrantedCheck: "Granted ✓",
  oauthStatusVerifying: "Verifying…",
  oauthStatusProbeFailed: "Handshake failed",
  oauthStatusRetryConsent: "Re-auth needed",
  oauthFallbackHint:
    "If browser callback is blocked or no OAuth Client ID is configured, switch to a 16-character App Password anytime.",
  oauthCallbackListeningLocalhost: "Listening on localhost callback",
  oauthOutlookDefaultHint:
    "Opened Microsoft sign-in in your default browser. If no built-in Client ID is present, set your Azure public client ID in Settings.",
  oauthOutlookFallbackHint:
    "Personal Outlook / Hotmail and Microsoft 365 use PKCE S256 public-client OAuth (redirect URI http://localhost) with no Client Secret or legacy password required.",
  oauthConfigureClientIdBtn: "Configure OAuth Client ID",
  oauthVerifyingTitle: "Authorization received — verifying mail servers…",
  oauthVerifyingPill: "Verifying IMAP / SMTP…",
  oauthExchangingHint:
    "Received local browser callback — exchanging offline OAuth tokens…",
  oauthVerifyingHint:
    "Detected {email} — testing incoming IMAP and outgoing SMTP servers…",
  oauthProbeFailedTitle:
    "Browser authorized, but mail protocol verification failed",
  oauthBrowserIncompleteTitle: "Browser authorization incomplete",
  oauthConfigFailedTitle: "Could not start OAuth sign-in",
  oauthVaultFailedTitle: "Could not save token to local vault",
  oauthProbeImapRejectedBadge: "× 3/4 IMAP rejected",
  oauthProbeSmtpBlockedBadge: "× 4/4 SMTP blocked",
  oauthProbeStepBlockedBadge: "× {step}/4 {stage} blocked",
  oauthReverifyBtn: "Re-authorize & verify",
  oauthOpenOutlookImapBtn: "Open Outlook Web IMAP settings",
  oauthOutlookMailboxLabel: "Primary Outlook / Microsoft 365 email address",
  oauthOutlookMailboxHint:
    "Enter the full email address that connected in the previous version, then select the same Microsoft account in your browser.",
  oauthOutlookMailboxRetry: "Authorize again with this email",
  oauthOutlookReceiveOnlyTitle: "Outlook connected for incoming mail",
  oauthOutlookReceiveOnlyDetail:
    "Sending is unavailable. Reauthorize in Settings → Accounts, or send on Outlook on the web.",
  oauthOutlookReceiveOnlyBadge: "Receive only",
  oauthOutlookGraphBadge: "Send via Graph",
  oauthOutlookSendBlocked:
    "This account can only receive mail. Select a different sender.",
  oauthOpenMicrosoftAliasBtn: "Manage Microsoft primary alias",
  oauthOpenGmailImapBtn: "Open Gmail Forwarding & IMAP",
} satisfies typeof zhProviderConnect;
