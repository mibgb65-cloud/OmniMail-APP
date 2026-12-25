import type { LEGAL_DOCS } from "../data/legalDocsZh.ts";

export const LEGAL_DOCS_EN: typeof LEGAL_DOCS = {
  terms: {
    title: "Terms of Service",
    badge: "Official · V1.1",
    updatedAt: "Effective: Nov 28, 2026",
    sections: [
      {
        heading: "1. Open-Source Nature & License",
        body: "OmniMail is a local-first desktop multi-account email workspace (for Windows, macOS, and Linux) distributed under the GNU Affero General Public License v3.0 (AGPL-3.0-only). It operates without any centralized cloud account system or subscription fees, with full source code open for community inspection and security auditing.",
      },
      {
        heading: "2. Mailbox Connection & Authorization",
        body: "OmniMail connects directly to email providers as a standard client via official browser PKCE OAuth 2.0 (127.0.0.1 loopback), dedicated app-specific passwords, isolated web sessions, or standard IMAP/SMTP protocols. Web login passwords are never requested or stored. Users remain subject to each mail provider's terms and sending quotas.",
      },
      {
        heading: "3. Sender Identity & Lawful Use",
        body: "OmniMail provides original-account reply locking, undo-send buffering, and external link confirmation to prevent accidental actions, while all mail transmissions are initiated solely by the user. Users must not use the software for spam, phishing, malware distribution, or unlawful activities.",
      },
      {
        heading: "4. AI Assistant & Translation Boundaries",
        body: "OmniMail includes on-demand mail translation and optional Bring-Your-Own-Key (BYOK) multi-model AI tools. Generated summaries, action items, and reply drafts are provided strictly as assistive references; users must review and explicitly send any reply, and OmniMail never dispatches emails autonomously.",
      },
      {
        heading: "5. Local Data Custody & High-Impact Actions",
        body: "Raw messages, full-text indexes, contacts, and inbox rules reside in your chosen local directory, with credentials encrypted via Windows DPAPI, macOS Keychain, or Linux Secret Service. Permanent message deletion, emptying Trash, removing accounts, and wiping workspace data require explicit confirmation. Please export periodic local backups.",
      },
      {
        heading: "6. Warranty Disclaimer & Official Updates",
        body: 'Pursuant to the GNU AGPL-3.0-only License, the software is provided "AS IS" without implied warranties of merchantability or third-party mail server uptime. Official Windows installers, macOS Universal DMGs, and Linux DEB packages are distributed via GitHub Releases with mandatory SHA-256 verification.',
      },
    ],
  },
  privacy: {
    title: "Privacy Policy",
    badge: "Official · V1.1",
    updatedAt: "Effective: Nov 28, 2026",
    sections: [
      {
        heading: "1. Zero Cloud Upload & Isolated Workspaces",
        body: "OmniMail upholds full local data sovereignty with zero developer relay servers, zero telemetry, zero behavioral analytics, and zero ad tracking. Each local workspace maintains physically isolated SQLite databases and Zstd archives, protected optionally by an Argon2id-derived PIN lock.",
      },
      {
        heading:
          "2. OS-Backed Vault (DPAPI, Keychain & Secret Service) & Ephemeral Sessions",
        body: "OAuth refresh tokens, app passwords, and AI API keys are never written in plaintext: they are encrypted via user-scoped Windows DPAPI into secrets.vault on Windows, protected by macOS Keychain on macOS, and protected via Freedesktop Secret Service (GNOME Keyring / KWallet) on Linux. Read-only agent mailboxes such as Meta Muse (@muse.ai) run in ephemeral memory and temporary directories wiped upon lock, switch, or exit.",
      },
      {
        heading: "3. Sanitized Rendering & Anti-Tracking",
        body: "Email HTML/CSS is sanitized via strict allowlists inside an isolated Shadow DOM sandbox. Remote tracking pixels and external CSS background images are blocked by default alongside local SPF/DKIM/DMARC anti-phishing checks, loading external media only upon explicit user consent.",
      },
      {
        heading: "4. Translation & 5-Step PrivacyGuard AI",
        body: "Launching OmniMail never transmits mail content in the background. Only when you trigger translation, invoke Omni AI, or explicitly enable auto-summary does the 5-step PrivacyGuard run: blocking verification/financial mails, redacting PII patterns, and sending only visible plain text without headers or attachments.",
      },
      {
        heading: "5. Transparent Outbound Network Scope",
        body: "Beyond connecting directly to your configured mail servers and using Outlook send permissions through Microsoft's official Graph API, outbound requests occur solely when invoking built-in translation, calling your configured BYOK AI endpoint, or querying official GitHub Releases metadata and SHA256SUMS.txt during update checks.",
      },
      {
        heading: "6. Data Portability, Redaction & Full Wipe",
        body: "You retain complete control to migrate your data directory, export workspace ZIP snapshots or .mbox archives, or irreversibly wipe all local caches, indexes, and encrypted credentials. Exported diagnostic bundles automatically strip passwords, tokens, API keys, message bodies, and email addresses.",
      },
      {
        heading: "7. Google API Services Limited Use Disclosure",
        body: "OmniMail's use and transfer to any other app of information received from Google APIs will adhere to the Google API Services User Data Policy, including the Limited Use requirements. Google OAuth scopes (openid, email, profile, and https://mail.google.com/) are used solely on your local computer for account identification and standard IMAP/SMTP XOAUTH2 synchronization and sending—with zero developer servers, zero ad targeting, and never used to train generalized AI/ML models. You may wipe local tokens anytime or revoke access in Google Account Permissions.",
      },
    ],
  },
};
