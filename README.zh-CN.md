<div align="center">

<p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="desktop/frontend/src/assets/brand/logo-dark.svg">
    <img src="desktop/frontend/src/assets/brand/logo.svg" alt="OmniMail — 本地优先的桌面邮件与 AI 智能体工作台" width="84" height="84">
  </picture>
</p>

<h1>OmniMail</h1>

<h3>你的邮件，你的磁盘，你的 AI。</h3>

<p>
  本地优先、零云端账号的多源统一桌面邮件工作台，一站式管理<b>个人邮箱</b>、<b>企业邮箱</b>、<b>社区邮箱</b>与 <b>AI 智能体邮箱</b>，内置 <b>Omni AI</b>、本机 <b>Codex / Claude</b> 协同与本地 <b>MCP 服务</b>。
</p>

<p>
  <a href="#download"><b>下载安装</b></a> &nbsp;·&nbsp;
  <a href="#highlights">核心特性</a> &nbsp;·&nbsp;
  <a href="#providers">支持邮局</a> &nbsp;·&nbsp;
  <a href="#build">源码构建</a> &nbsp;·&nbsp;
  <a href="desktop/docs/README.md">项目文档</a> &nbsp;·&nbsp;
  <a href="./README.md">English</a>
</p>

<p>
  <a href="https://github.com/mibgb65-cloud/OmniMail-APP/releases"><img src="https://img.shields.io/github/v/release/mibgb65-cloud/OmniMail-APP?include_prereleases&label=release&style=flat-square&labelColor=27272a&color=2563eb" alt="最新版本"></a>
  <a href="https://github.com/mibgb65-cloud/OmniMail-APP/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/mibgb65-cloud/OmniMail-APP/ci.yml?branch=dev&label=ci&style=flat-square&labelColor=27272a" alt="CI 状态"></a>
  <a href="#download"><img src="https://img.shields.io/badge/platforms-Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-52525b?style=flat-square&labelColor=27272a" alt="支持平台"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0--only-52525b?style=flat-square&labelColor=27272a" alt="开源协议"></a>
  <a href="https://linux.do"><img src="https://img.shields.io/badge/LINUX-DO-e5a00d?style=flat-square&labelColor=27272a" alt="LINUX DO"></a>
</p>

</div>

---

<a id="download"></a>

## 下载安装

OmniMail 免费开源，基于 **Wails v3、纯 Go 1.27（零 CGO）与 React 19** 构建。所有功能均在本地运行、**无需任何云端账号**，应用内支持 Stable / Beta 双通道 SHA-256 校验自动更新。

| 平台 | 适用环境与安装包 | 下载 |
| :--- | :--- | :--- |
| **Windows** | Windows 10/11 x64 · `.exe` 安装程序 _（需系统内置 WebView2 Runtime）_ | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |
| **macOS** | macOS 12+ Universal（Apple Silicon / Intel）· `.dmg` _（本地 Ad-hoc 签名）_ | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |
| **Linux** | `amd64` / `arm64` · `.AppImage` / Arch `.pkg.tar.zst` / Debian `.deb` | [**Releases**](https://github.com/mibgb65-cloud/OmniMail-APP/releases) |

> **macOS 首次启动提示**：若系统 Gatekeeper 提示「已损坏 / 无法验证开发者」，在终端执行 `xattr -cr /Applications/OmniMail.app` 即可正常打开。

<details>
<summary><b>Windows 静默部署参数与 Linux 安装命令</b></summary>

<br>

```powershell
# Windows 静默安装（支持分别指定程序目录与邮件数据目录）
OmniMail-windows-Setup-vX.Y.Z.exe /S /CurrentUser /INSTDIR="C:\Apps\OmniMail" /DATADIR="D:\OmniMailData"
```

```bash
# Linux AppImage（需宿主机已安装 gtk3 与 webkit2gtk-4.1）
chmod +x ./OmniMail-linux-amd64-vX.Y.Z.AppImage && ./OmniMail-linux-amd64-vX.Y.Z.AppImage

# Arch Linux / Debian & Ubuntu
sudo pacman -U ./OmniMail-linux-amd64-vX.Y.Z.pkg.tar.zst
sudo apt install ./OmniMail-linux-amd64-vX.Y.Z.deb
```

</details>

<a id="highlights"></a>

## 核心特性

### 本地优先的高速邮件引擎
- **双连接同步与全量离线归档**：支持 IMAP `IDLE` 秒级推送、全量历史邮件断点补拉、**Outlook `.pst` / `.eml` / `.mbox` 导入**、SQLite WAL + FTS5 全文检索，以及 Zstd 压缩本地归档。
- **账户级独立网络代理**：支持按邮箱独立选择跟随系统、专用代理（HTTP / HTTPS / SOCKS5）或强制直连，外链图片亦按所属邮箱代理受控转发。

### 统一收件箱与联系人对话视图
- **双视图自由切换**：可在经典列表与聊天式**对话收件箱**之间一键切换，自动归并同一联系人的多个别名、识别多人讨论与通知订阅。
- **免 Key 保真翻译与本地附件预览**：无需配置 API Key 即可按需以 **原文 / 译文 / 双语对照** 流式翻译并保留排版；内置 PDF、Office、Markdown、CSV 与 ZIP 本地预览。
- **现代写信、日历与自动化**：TipTap 富文本写信支持发件身份锁定、**撤销发送**与**定时发送**；集成日历待办（`.ics` 冲突检测与 RSVP 回执）及支持干跑预览的**收件规则与自动化引擎**。

### 多智能体协同与内置本地 MCP
- **统一智能体侧栏（`Ctrl+J` / `Cmd+J`）**：同时支持内置 **Omni AI**（BYOK：OpenAI、Claude、Gemini、DeepSeek、Ollama 及兼容网关）与本机 **Codex、Claude、WorkBuddy / CodeBuddy、Antigravity**，具备只读资料库、文件与图片上传及逐条确认命令行权限。
- **内置本地 HTTP MCP 与只读 API**：提供仅监听 `127.0.0.1` 的 Streamable HTTP MCP 服务，让 Claude Code、Codex、Cursor 等外部智能体在独立密钥、16 项细粒度权限与桌面发信审批卡约束下安全协作。

### 默认透明的隐私与安全边界
- **零云账号、零遥测**：凭据、邮件原文与全文索引 100% 留在本机磁盘，无任何后台埋点。
- **多本地空间物理隔离**：支持创建独立工作空间（如个人、工作、社区），提供可选 **Argon2id PIN 锁**与系统原生凭据库加密（Windows DPAPI / macOS Keychain / Linux Secret Service）。
- **安全渲染与 5 步 `PrivacyGuard`**：Shadow DOM 隔离阅读、可逆外链追踪像素拦截、SPF/DKIM/DMARC 钓鱼警示、硬拦截验证码与财务敏感邮件、云端调用前 PII 脱敏，以及发信人工终审确认。

<a id="providers"></a>

## 支持邮局与协议

内置 **18+ 个人、企业、社区与 AI 智能体邮箱预设**，完整支持 **Fastmail / 通用 JMAP** 以及任意标准 **IMAP / SMTP** 邮局（支持 DNS MX 自动识别）。

<details>
<summary><b>查看全部内置支持列表</b></summary>

<br>

| 社区与智能体邮箱 | 个人邮箱 | 企业邮箱 | 开放协议与迁移 |
| :--- | :--- | :--- | :--- |
| Linux.do 社区邮箱 | Gmail（OAuth2 / 应用专用密码） | 腾讯企业邮 | Fastmail（JMAP） |
| Meta Muse（`@muse.ai`） | Outlook / Hotmail（OAuth2 + Graph） | 阿里企业邮 | 通用 JMAP |
| 腾讯 WorkBuddy | QQ 邮箱 / Foxmail | 网易灵犀企业邮 | 通用 IMAP / SMTP |
| | 网易 `163` / `126`（`RFC2971`） | 飞书 / Lark 邮箱 | DNS MX 自动识别 |
| | Apple iCloud · Yahoo · Yandex · Naver | 263 企业邮 · Zoho Workplace | Outlook `.pst` 导入 |

</details>

<a id="build"></a>

## 源码构建

需安装 **Go 1.27+**、**Node.js 22.19.0**（[`.nvmrc`](.nvmrc)）、**pnpm 12.6.0**、**Task** 与 **Wails v3.1.0**：

```bash
git clone https://github.com/mibgb65-cloud/OmniMail-APP.git
cd OmniMail-APP

task setup   # 安装锁定的 Go 模块与前端依赖
task dev     # 启动原生桌面窗口与 Vite 热更新
task build   # 构建开发版可执行文件（Windows 输出至 desktop/bin/omnimail-dev.exe）
task verify  # 执行绑定生成、格式检查、Lint、类型检查、测试与构建
```

完整环境准备与三平台打包命令请见 [构建与打包指南](desktop/docs/development/BUILD.md) 与 [`Taskfile.yml`](Taskfile.yml)。

## 仓库结构与文档

仓库按端拆分：[`desktop/`](desktop/docs/README.md)（Wails v3 + Go + React 桌面端）、[`android/`](android/docs/README.md) 与 [`ios/`](ios/docs/README.md)。

- **产品与架构**：[桌面端文档总索引](desktop/docs/README.md) · [产品范围（PRD）](desktop/docs/product/PRD.md) · [架构概览](desktop/docs/architecture/OVERVIEW.md)
- **集成与工程**：[本地集成与 MCP](desktop/docs/development/LOCAL_INTEGRATIONS.md) · [构建与打包指南](desktop/docs/development/BUILD.md) · [Git 分支工作流](desktop/docs/development/GIT_WORKFLOW.md)

## 社区与贡献

- **参与贡献**：基于最新 `origin/dev` 切出分支，保持手写源码单文件不超过 **200 行**（见 [编码规范](desktop/docs/development/CODING_RULES.md)），本地通过 `task verify` 后向 `dev` 发起 PR——详见 [CONTRIBUTING.md](CONTRIBUTING.md) 与 [CLA.md](CLA.md)。
- **特别致谢**：感谢 [**LINUX DO 社区**](https://linux.do) 在社区邮箱接入与本地优先 AI 工作流上的启发与交流；感谢 [Wails](https://wails.io)、[Go](https://go.dev)、[React](https://react.dev)、[emersion/go-imap](https://github.com/emersion/go-imap) 与 [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) 等上游开源项目。

## Star History

<a href="https://www.star-history.com/#mibgb65-cloud/OmniMail-APP&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=mibgb65-cloud/OmniMail-APP&type=Date" />
  </picture>
</a>

## 开源协议

[AGPL-3.0-only](./LICENSE)。Copyright (c) 2026 Mimanchi / OmniMail Studio。外部代码贡献须签署 [OmniMail CLA](./CLA.md)；如需商业授权或闭源分发许可，请联系维护者。OmniMail 名称、Logo 及官方品牌资产归 Mimanchi / OmniMail Studio 所有，不随源代码协议自动授权。
