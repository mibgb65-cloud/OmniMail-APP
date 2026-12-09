import type { ProviderCatalogItem, ProviderId } from "../types/account.ts";

export type ProviderLocaleCopy = Pick<
  ProviderCatalogItem,
  | "name"
  | "subtitle"
  | "domainHint"
  | "emailPlaceholder"
  | "badgeText"
  | "guideTitle"
  | "guideSummary"
  | "steps"
> & { oauthSteps?: string[]; note?: string };

export const EN_PROVIDERS_PRIMARY: Partial<
  Record<ProviderId, ProviderLocaleCopy>
> = {
  fastmail: {
    name: "Fastmail",
    subtitle: "API token · JMAP live push",
    domainHint: "fastmail.com",
    emailPlaceholder: "name@fastmail.com",
    badgeText: "JMAP · Live push",
    guideTitle: "Connect Fastmail",
    guideSummary: "Use a Fastmail API token to connect your mailbox.",
    steps: [
      "Open Settings → Privacy & Security in Fastmail.",
      "Create an API token with mail access.",
      "Enter your email and API token, then test the connection.",
    ],
  },
  gmail: {
    name: "Gmail",
    subtitle: "Google Account · Browser OAuth",
    domainHint: "gmail.com / googlemail.com",
    emailPlaceholder: "Enter your full Gmail address",
    badgeText: "OAuth",
    guideTitle: "Gmail · Browser OAuth",
    guideSummary:
      "Sign in via Google in your default browser without storing your web password.",
    steps: [
      "Enable 2-Step Verification on Google and confirm IMAP access in Gmail.",
      "Generate a 16-character App Password in Google Account Security (spaces stripped automatically).",
      "Return here to enter your email and dedicated credential, then test incoming and outgoing mail.",
    ],
    oauthSteps: [
      "Open the official Google authorization page in your default browser.",
      "Choose your Google account and grant mail sync permissions.",
      "Return to OmniMail automatically via local callback to start initial sync.",
    ],
  },
  outlook: {
    name: "Outlook",
    subtitle: "Microsoft 365 / Hotmail · Browser OAuth 2.0",
    domainHint: "outlook.com / hotmail.com / Microsoft 365",
    emailPlaceholder: "Enter your full Outlook or Hotmail address",
    badgeText: "OAuth",
    guideTitle: "Outlook · Browser OAuth 2.0",
    guideSummary:
      "Sign in with Microsoft Entra public-client PKCE S256 and auto-route personal or Microsoft 365 SMTP.",
    steps: [
      "Open the authorization page in your default browser and sign in to Outlook, Hotmail, or Microsoft 365.",
      "Approve mail and offline access. If SMTP is disabled, OmniMail will try Microsoft Graph for sending.",
      "For self-built clients, enter your Azure public-client Application ID in Settings > Accounts.",
    ],
    oauthSteps: [
      "Sign in to Microsoft / Outlook in your browser and let the app receive and send mail.",
      "Receive PKCE tokens over localhost loopback with automatic personal vs. Microsoft 365 SMTP routing.",
      "If no built-in Client ID is present, open Settings > Accounts below to configure your Azure Client ID.",
    ],
  },
  qq: {
    name: "QQ Mail",
    subtitle: "QQ / Foxmail · IMAP & Authorization Code",
    domainHint: "qq.com / foxmail.com",
    emailPlaceholder: "Enter your full QQ or Foxmail address",
    badgeText: "Auth Code",
    guideTitle: "QQ Mail · Authorization Code",
    guideSummary:
      "QQ Mail requires a 16-character IMAP/SMTP authorization code instead of your QQ password.",
    steps: [
      "Open QQ Mail web settings and enable IMAP / SMTP client service.",
      "Generate a 16-character authorization code; do not enter your QQ login password.",
      "Return here to enter your email and dedicated credential, then test incoming and outgoing mail.",
    ],
  },
  netease: {
    name: "NetEase Mail",
    subtitle: "163.com / 126.com · Auto-matched by domain",
    domainHint: "163.com / 126.com",
    emailPlaceholder: "name@163.com or name@126.com",
    badgeText: "163 / 126",
    guideTitle: "NetEase Mail (163 / 126) · Auth Code",
    guideSummary:
      "Automatically matches IMAP/SMTP hosts for @163.com, @126.com, or @yeah.net.",
    steps: [
      "Enable IMAP / SMTP service in NetEase Mail web client settings.",
      "Create a client authorization code; 163 and 126 hosts auto-match by domain suffix.",
      "Return here to enter your email and dedicated credential, then test incoming and outgoing mail.",
    ],
  },
  linuxdo: {
    name: "Linux Do Mail",
    subtitle: "linux.do · Dedicated Client Token",
    domainHint: "linux.do",
    emailPlaceholder: "Enter your full Linux Do email address",
    badgeText: "Token",
    guideTitle: "Linux Do · Dedicated Client Token",
    guideSummary:
      "Connect over TLS using a client access token issued from the community mail portal.",
    steps: [
      "Confirm you have active Linux Do mail access rather than a forum-only account.",
      "Generate a dedicated mail client access token on the official token page.",
      "Return here to enter your email and dedicated credential, then test incoming and outgoing mail.",
    ],
  },
};
