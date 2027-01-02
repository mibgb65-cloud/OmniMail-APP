<div align="center">

<p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="desktop/frontend/src/assets/brand/logo-dark.svg">
    <img src="desktop/frontend/src/assets/brand/logo.svg" alt="OmniMail — Local-first desktop email and AI agent workspace" width="84" height="84">
  </picture>
</p>

<h1>OmniMail</h1>

<h3>Your mail, your disk, your AI.</h3>

<p>
  A local-first, zero-cloud-account desktop email workbench for <b>personal</b>, <b>enterprise</b>, <b>community</b>, and <b>AI agent</b> mailboxes — with built-in <b>Omni AI</b>, local <b>Codex / Claude</b> copilots, and a local <b>MCP server</b>.
</p>

<p>
  <a href="#download"><b>Download</b></a> &nbsp;·&nbsp;
  <a href="#highlights">Highlights</a> &nbsp;·&nbsp;
  <a href="#providers">Providers</a> &nbsp;·&nbsp;
  <a href="#build">Build</a> &nbsp;·&nbsp;
  <a href="desktop/docs/README.md">Docs</a> &nbsp;·&nbsp;
  <a href="./README.zh-CN.md">简体中文</a>
</p>

<p>
  <a href="https://github.com/mibgb65-cloud/OmniMail-APP/releases"><img src="https://img.shields.io/github/v/release/mibgb65-cloud/OmniMail-APP?include_prereleases&label=release&style=flat-square&labelColor=27272a&color=2563eb" alt="Latest release"></a>
  <a href="https://github.com/mibgb65-cloud/OmniMail-APP/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/mibgb65-cloud/OmniMail-APP/ci.yml?branch=dev&label=ci&style=flat-square&labelColor=27272a" alt="CI"></a>
  <a href="#download"><img src="https://img.shields.io/badge/platforms-Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-52525b?style=flat-square&labelColor=27272a" alt="Platforms"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0--only-52525b?style=flat-square&labelColor=27272a" alt="License"></a>
  <a href="https://linux.do"><img src="https://img.shields.io/badge/LINUX-DO-e5a00d?style=flat-square&labelColor=27272a" alt="LINUX DO"></a>
</p>

</div>

---

<a id="download"></a>

## Download & Install

OmniMail is free, open source, and built with **Wails v3, pure Go 1.27 (`CGO_ENABLED=0`), and React 19**. Everything runs locally with **no vendor cloud account** and supports in-app Stable / Beta updates with SHA-256 verification.

| Platform | Target & Requirements | Download |
| :--- | :--- | :--- |
| **Windows** | Windows 10/11 x64 · `.exe` installer _(requires WebView2 Runtime)_ | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |
| **macOS** | macOS 12+ Universal (Apple Silicon & Intel) · `.dmg` _(ad-hoc signed)_ | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |
| **Linux** | `amd64` & `arm64` · `.AppImage` / Arch `.pkg.tar.zst` / Debian `.deb` | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |

> **macOS first launch**: If Gatekeeper reports the ad-hoc signed app as damaged or unverified, run `xattr -cr /Applications/OmniMail.app`.

<details>
<summary><b>Windows silent deployment & Linux install commands</b></summary>

<br>

```powershell
# Windows silent install (supports separate app & data directories)
OmniMail-windows-Setup-vX.Y.Z.exe /S /CurrentUser /INSTDIR="C:\Apps\OmniMail" /DATADIR="D:\OmniMailData"
```

```bash
# Linux AppImage (requires gtk3 & webkit2gtk-4.1)
chmod +x ./OmniMail-linux-amd64-vX.Y.Z.AppImage && ./OmniMail-linux-amd64-vX.Y.Z.AppImage

# Arch Linux / Debian & Ubuntu
sudo pacman -U ./OmniMail-linux-amd64-vX.Y.Z.pkg.tar.zst
sudo apt install ./OmniMail-linux-amd64-vX.Y.Z.deb
```

</details>

<a id="highlights"></a>

## Highlights

### Local-First Mail Engine, Built for Speed
- **Dual-connection sync & full offline archive**: Real-time IMAP `IDLE` push, resumable full-history backfill, **Outlook `.pst` / `.eml` / `.mbox` import**, SQLite WAL + FTS5 full-text search, and Zstd compressed local storage.
- **Per-account network routing**: Choose system proxy, dedicated per-account proxy (HTTP / HTTPS / SOCKS5), or direct connection — including proxied remote-image fetching.

### Unified Inbox & People Conversation View
- **Two views, one workspace**: Switch between classic list view and a chat-like **People Conversation View** that merges contact aliases, groups multi-party threads, and separates newsletters.
- **Built-in fidelity translation & document preview**: Translate emails on demand in **Original / Translated / Bilingual** modes with zero API key setup, and preview PDF, Office, Markdown, CSV, and ZIP attachments locally.
- **Modern composer, calendar & automation**: TipTap rich-text composer with identity locking, **Undo Send**, and **Scheduled Send**; integrated calendar & to-do (`.ics` RSVP & conflict detection); and multi-condition **inbox rules & automation** with dry-run previews.

### Multi-Agent Copilot & Built-In Local MCP
- **One sidebar for every agent (`Ctrl+J` / `Cmd+J`)**: Run built-in **Omni AI** (BYOK: OpenAI, Claude, Gemini, DeepSeek, Ollama, OpenAI-compatible gateways) alongside local **Codex, Claude, WorkBuddy / CodeBuddy, and Antigravity** with read-only file libraries, file/image uploads, and per-command shell confirmation.
- **Local HTTP MCP & Read-Only API**: Built-in `127.0.0.1` Streamable HTTP MCP server lets external agents (Claude Code, Codex, Cursor, etc.) search, read, organize, and draft emails under scoped keys, 16 granular permissions, and desktop send-approval cards.

### Privacy & Security by Default
- **Zero cloud accounts, zero telemetry**: Credentials, raw messages, and search indexes stay 100% on your disk.
- **Isolated local workspaces**: Physically separate profiles (Personal, Work, Community) with optional **Argon2id PIN lock** and OS-native secret vaults (Windows DPAPI, macOS Keychain, Linux Secret Service).
- **Safe rendering & 5-step `PrivacyGuard`**: Shadow DOM isolation, reversible remote-image tracker blocking, SPF/DKIM/DMARC phishing alerts, hard-blocking for OTP/financial mail, PII redaction before cloud calls, and mandatory human approval before sending.

<a id="providers"></a>

## Supported Providers

Built-in presets for **18+ personal, enterprise, community, and AI agent mailboxes**, plus **Fastmail / generic JMAP** and any standard **IMAP / SMTP** server with DNS MX auto-discovery.

<details>
<summary><b>View all built-in providers</b></summary>

<br>

| Community & AI Agent | Personal | Enterprise | Open Protocols |
| :--- | :--- | :--- | :--- |
| Linux.do Mail | Gmail (OAuth2 / App Password) | Tencent Exmail | Fastmail (JMAP) |
| Meta Muse (`@muse.ai`) | Outlook / Hotmail (OAuth2 + Graph) | Alibaba Mail | Generic JMAP |
| Tencent WorkBuddy | QQ / Foxmail | NetEase Lingxi | Generic IMAP / SMTP |
| | NetEase `163` / `126` (`RFC2971`) | Feishu / Lark Mail | DNS MX Auto-Detect |
| | Apple iCloud · Yahoo · Yandex · Naver | 263 Mail · Zoho Workplace | Outlook `.pst` Import |

</details>

<a id="build"></a>

## Build from Source

Requires **Go 1.27+**, **Node.js 22.19.0** ([`.nvmrc`](.nvmrc)), **pnpm 12.6.0**, **Task**, and **Wails v3.1.0**:

```bash
git clone https://github.com/mibgb65-cloud/OmniMail-APP.git
cd OmniMail-APP

task setup   # Install locked Go modules and frontend dependencies
task dev     # Launch desktop app with Vite hot reload
task build   # Build development binary (Windows outputs desktop/bin/omnimail-dev.exe)
task verify  # Run bindings, format, lint, typecheck, tests, vet, and build
```

See the [Build & Release Guide](desktop/docs/development/BUILD.md) and [`Taskfile.yml`](Taskfile.yml) for full environment setup and multi-platform packaging.

## Workspace & Documentation

This repository is organized by platform: [`desktop/`](desktop/docs/README.md) (Wails v3 + Go + React), [`android/`](android/docs/README.md), and [`ios/`](ios/docs/README.md).

- **Product & Architecture**: [Desktop Docs Index](desktop/docs/README.md) · [Product Scope (PRD)](desktop/docs/product/PRD.md) · [Architecture Overview](desktop/docs/architecture/OVERVIEW.md)
- **Integrations & Workflows**: [Local Integrations & MCP](desktop/docs/development/LOCAL_INTEGRATIONS.md) · [Build & Release Guide](desktop/docs/development/BUILD.md) · [Git Workflow](desktop/docs/development/GIT_WORKFLOW.md)

## Community & Contributing

- **Contributing**: Branch off `origin/dev`, keep handwritten source files under **200 lines** ([Coding Rules](desktop/docs/development/CODING_RULES.md)), pass `task verify`, and open a PR targeting `dev` — see [CONTRIBUTING.md](CONTRIBUTING.md) and [CLA.md](CLA.md).
- **Acknowledgments**: Special thanks to the [**LINUX DO Community**](https://linux.do) for open discussion and inspiration around community mailboxes and local-first AI workflows, and to [Wails](https://wails.io), [Go](https://go.dev), [React](https://react.dev), [emersion/go-imap](https://github.com/emersion/go-imap), and [modernc.org/sqlite](https://gitlab.com/cznic/sqlite).

## Star History

<a href="https://www.star-history.com/#mibgb65-cloud/OmniMail-APP&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date" />
  </picture>
</a>

## License

[AGPL-3.0-only](./LICENSE). Copyright (c) 2026 Mimanchi / OmniMail Studio. External contributions require signing the [OmniMail CLA](./CLA.md). For commercial or closed-source licensing, please contact the maintainers. The OmniMail name, logo, and brand assets belong to Mimanchi / OmniMail Studio and are not covered by the source license.
