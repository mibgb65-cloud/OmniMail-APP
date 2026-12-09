export interface LegalDocSection {
  heading: string;
  body: string;
}

export interface LegalDocument {
  title: string;
  badge: string;
  updatedAt: string;
  sections: LegalDocSection[];
}

export const LEGAL_DOCS: Record<"terms" | "privacy", LegalDocument> = {
  terms: {
    title: "用户协议",
    badge: "正式版 · V1.1",
    updatedAt: "生效日期：2026-11-28",
    sections: [
      {
        heading: "1. 软件性质与开源许可",
        body: "OmniMail 是一款基于 MIT 开源许可证发布的本地优先（Local-First）桌面多源邮件工作台（支持 Windows、macOS 与 Linux）。软件不设中心化注册账号体系，不收取订阅费用，源代码公开透明并接受社区审阅与安全监督。",
      },
      {
        heading: "2. 邮箱接入与授权规范",
        body: "本软件作为客户端工具，通过官方系统浏览器 PKCE OAuth 2.0（127.0.0.1 环回回调）、客户端专用授权码、隔离网页会话或标准 IMAP/SMTP 协议直连各邮件服务商。OmniMail 不索取、不留存邮箱网页明文登录密码；用户接入及使用各邮局服务时，仍须遵守对应服务商的服务条款与发信配额规范。",
      },
      {
        heading: "3. 发件身份与合规使用",
        body: "软件提供回复原收件账户锁定、撤回发送缓冲与外链二次确认等防误触能力，但所有邮件收发行为均由用户本人发起。用户不得利用本软件发送垃圾邮件、网络钓鱼、恶意代码或从事任何违反法律法规的活动，相关通信内容及法律责任由账户持有人自行承担。",
      },
      {
        heading: "4. AI 辅助与翻译服务边界",
        body: "软件内置按需触发的正文翻译及可选的自有密钥（BYOK）多模型 AI 辅助功能。AI 生成的摘要、待办提取与回复草稿仅供阅读和写作参考，可能存在偏差；所有回复内容均须由用户人工核对并主动点击发送，软件绝不代替用户自动外发邮件。",
      },
      {
        heading: "5. 本地数据管理与高风险确认",
        body: "邮件原文、全文索引、联系人及规则均保存在用户选定的本机数据目录，凭据经 Windows DPAPI、macOS Keychain 或 Linux Secret Service 系统级加密存储。执行永久删除邮件、清空回收站、移除账户或抹除本地空间数据前，界面均会弹出二次风险确认；请妥善管理本机存储并定期导出备份。",
      },
      {
        heading: "6. 免责声明与版本分发",
        body: "依据 MIT 开源许可条款，本软件按「现状（AS IS）」免费提供，不对特定商业场景适用性或第三方邮局服务连续性作默示担保。官方 Windows 安装向导、macOS Universal DMG 与 Linux DEB 软件包统一通过 GitHub Releases 分发并附带强制 SHA-256 强校验，用户可随时在设置中切换通道或关闭自动检查。",
      },
    ],
  },
  privacy: {
    title: "隐私政策",
    badge: "正式版 · V1.1",
    updatedAt: "生效日期：2026-11-28",
    sections: [
      {
        heading: "1. 零云端上传与本地空间隔离",
        body: "OmniMail 坚持「数据主权完全归属本机」原则，不部署任何收集用户数据的中转服务端，无遥测上报、无行为埋点、无广告追踪。每个本地工作空间拥有物理隔离的 SQLite 数据库与 Zstd 压缩归档目录，并支持独立启用 Argon2id 密码学派生 PIN 锁。",
      },
      {
        heading: "2. 三平台系统级加密与只读内存边界",
        body: "OAuth 刷新令牌、客户端授权码及 AI API Key 永不明文落盘：在 Windows 上经当前用户级 Windows DPAPI 加密写入本地凭据盒（secrets.vault），在 macOS 上由系统原生 macOS Keychain（钥匙串）保护，在 Linux 上通过 Freedesktop Secret Service（GNOME Keyring / KWallet）保护。Meta Muse（@muse.ai）等只读智能体会话仅驻留活跃内存与独占临时目录，切换空间、锁屏或退出应用时立即销毁。",
      },
      {
        heading: "3. 邮件净化渲染与反追踪防护",
        body: "邮件 HTML/CSS 经严格白名单净化后在 Shadow DOM 隔离沙箱内渲染；默认拦截一切外链追踪图片与远程 CSS 背景图，并在本地离线解析 SPF/DKIM/DMARC 认证头识别伪造钓鱼风险，仅在用户显式放行后按需加载外部图片。",
      },
      {
        heading: "4. 邮件翻译与 BYOK AI 隐私防线",
        body: "安装或启动本软件不会后台外传任何邮件内容。仅在用户主动点击翻译、调用 AI 助手或显式开启阅读自动摘要时，才经五步 PrivacyGuard 门禁处理：强制拦截验证码与金融账单等高敏邮件；发往云端前自动脱敏手机号、证件号、银行卡与密钥串；仅传输当前可见正文与可选主题，永不上传邮件头或任何附件。",
      },
      {
        heading: "5. 网络出站连接透明披露",
        body: "除直连用户配置的邮件服务器（IMAP/SMTP/OAuth/智能体网关）以及通过微软官方 Microsoft Graph 使用 Outlook 发件权限外，客户端仅在触发内置翻译时请求公开翻译接口、在调用 BYOK AI 时直连用户指定的模型端点，以及在检查更新时访问 GitHub 官方 Releases 接口拉取版本信息与 SHA-256 校验清单。",
      },
      {
        heading: "6. 数据迁移、脱敏诊断与彻底抹除",
        body: "用户可随时在「设置 → 存储与迁移」中迁移本地数据目录、导出空间 ZIP 备份与标准 .mbox 归档，或在「隐私与安全」中一键抹除本机全部缓存、索引与加密凭据；手动导出的故障诊断包会自动剔除密码、令牌、API Key、邮件正文及收发件人隐私信息。",
      },
      {
        heading: "7. Google API 有限使用合规声明（Limited Use）",
        body: "OmniMail 对从 Google API 获取信息的访问、使用及传输严格遵守《Google API 服务用户数据政策》（Google API Services User Data Policy，含 Limited Use 有限使用要求）。Gmail OAuth 授权请求的 openid、email、profile 与 https://mail.google.com/ 仅在本机用于识别账号身份及标准 IMAP/SMTP XOAUTH2 邮件同步与收发，零开发者服务器中转、无广告用途、绝不用于训练通用 AI/ML 模型；用户可随时在本机抹除凭据或前往 Google 账号权限页撤销授权。",
      },
    ],
  },
};
