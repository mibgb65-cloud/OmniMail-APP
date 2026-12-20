export const otp = {
  tokenHint: "Enter your Cloudflare API token",
  accountHint: "Enter the 32-character Cloudflare account ID",
  title: "Verification code extraction",
  enable: "Extract codes from new email",
  privacy:
    "Only recent messages likely to contain codes are checked. Sensitive mail stays blocked from AI summaries.",
  cloudNotice:
    "Clairic sends up to 2,000 characters of plain text to Cloudflare or your gateway. No HTML or attachments are sent. Custom gateways set their own retention policies. If the service is unavailable, extraction runs locally. Uncertain results are skipped.",
  localNotice:
    "Local mode does not send email excerpts to any external service.",
  confirm: "Agree and enable",
  cancel: "Cancel",
  cloud: "Clairic and local extraction",
  local: "On this device only",
  zeroRetention: "Clairic · Zero retention",
  localSource: "Local extraction",
  disabled: "Off",
  gatewayMode: "Clairic · Custom gateway",
  cloudPending: "Clairic not configured · Local extraction",
  showInToast: "Show the code in system notifications",
  toastHint:
    "The code may be visible on the lock screen or in notification history.",
  autoCopy: "Automatically copy on arrival",
  clipboardHint:
    "Replaces the current clipboard and may appear in clipboard history.",
  markRead: "Mark as read after manual copy",
  account: "Cloudflare Account ID",
  token: "Workers AI API Token",
  stored: "Token saved securely",
  clear: "Clear token",
  gateway: "Custom Worker gateway URL (optional)",
  test: "Test connection",
  save: "Save configuration",
  saved: "Verification code settings saved",
  testOK:
    "Sample {code} · {confidence}% confidence · {passes} passes · {ms} ms",
  testFail:
    "Connection failed. Check your proxy, gateway and the token’s Workers AI permissions.",
  notConfigured: "Enter an account ID or gateway URL and an API token.",
  saveFail:
    "Could not save verification code settings. Check the inputs and try again.",
  code: "Code",
  clairicSource: "Extracted by Clairic",
  defaultWindow: "Default quick-copy window, not the issuer’s validity period",
  expiresIn: "{time} left",
  expired: "Expired",
  copy: "Copy",
  copyAndRead: "Copy and mark as read",
  copyOnly: "Copy",
  copied: "✓ Copied",
  copiedRead: "✓ Copied and marked read",
  copyFailed:
    "Could not copy: the code expired or the clipboard is unavailable.",
  autoCopied: "Automatically copied to clipboard",
  original: "Open original email →",
  dismiss: "Dismiss verification code reminder",
  confidence: "Clairic · {confidence}%",
};
