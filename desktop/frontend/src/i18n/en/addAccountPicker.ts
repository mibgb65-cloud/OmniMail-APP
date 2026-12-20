import type { addAccountPicker as zhPicker } from "../zh/addAccountPicker.ts";

export const addAccountPicker: typeof zhPicker = {
  pickerManualBtn: "Manual IMAP / SMTP",

  pickerCategoryHeading: "Categories",
  pickerCatAll: "All Providers",
  pickerCatAgent: "Agent mail",
  pickerCatStandard: "Personal & Standard",
  pickerCatEnterprise: "Enterprise Mail",

  pickerAuthModesHeading: "Sign-in options",
  pickerModeOAuth: "OAuth 2.0",
  pickerModeAuthCode: "Client App Password",
  pickerModeMxProbe: "Domain detection",
  pickerModeAgentGateway: "Agent mail",

  pickerManualCardTitle: "Manual IMAP / SMTP",
  pickerManualCardSub: "For self-hosted and other work accounts",
  pickerVaultFootnote: "Sign-in information is encrypted in this workspace.",

  pickerSearchPlaceholder: "Search providers, domains or servers",
  pickerSearchAria: "Search mail providers",
  pickerClearSearchAria: "Clear search query",
  pickerSummaryCount: "{category} · {count} providers",

  pickerGroupAgentHint: "Sign in from OmniMail",
  pickerGroupStandardHint: "Receive mail via IMAP and send via SMTP",
  pickerGroupEnterpriseHint:
    "Find server settings from your work email address",

  pickerCustomCardTitle: "Other accounts",
  pickerCustomCardSub: "Enter server addresses and ports",
  pickerCustomCardBadge: "Standard",

  pickerEnterpriseOAuthTitle: "Microsoft 365 & Google Workspace Enterprise",
  pickerEnterpriseOAuthSub:
    "Sign in to your work account in a browser and grant access.",
  pickerEnterpriseM365Btn: "Microsoft 365",
  pickerEnterpriseGwsBtn: "Google Workspace",
  pickerEnterpriseManualTitle: "Other work accounts",
  pickerEnterpriseManualSub:
    "Enter your email address to find the server settings.",
  pickerEnterpriseManualBtn: "Configure",

  pickerEmptyTitle: "No Matching Providers",
  pickerEmptyDesc: "Try another keyword or set up IMAP / SMTP manually.",
  pickerClearSearchBtn: "Clear Search",
};
