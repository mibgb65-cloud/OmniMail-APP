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
        body: "OmniMail 是一款基于 GNU AGPL-3.0-only 开源许可证发布、数据保存在本机的桌面邮件工作台（支持 Windows、macOS 与 Linux）。软件无需注册 OmniMail 账号，不收取订阅费用，源代码公开透明，欢迎社区审阅与监督。",
      },
      {
        heading: "2. 邮箱接入与授权规范",
        body: "本软件作为邮件客户端工具，通过系统默认浏览器 OAuth 2.0（本机回调）、客户端专用授权码、独立网页会话或标准 IMAP / SMTP 协议直连各邮件服务商。OmniMail 不索取、不保存邮箱网页明文登录密码；使用各邮件服务时，请遵守对应服务商的服务条款与发信配额规范。",
      },
      {
        heading: "3. 发件身份与合规使用",
        body: "软件提供回复原收件账户锁定、撤销发送缓冲与外链二次确认等防误触功能，所有邮件收发均由用户本人发起。请勿利用本软件发送垃圾邮件、钓鱼内容、恶意代码或从事违法违规活动，相关通信内容及法律责任由账户持有人自行承担。",
      },
      {
        heading: "4. AI 辅助与翻译服务边界",
        body: "软件提供按需触发的正文翻译及可选的自有密钥 AI 辅助功能。AI 生成的摘要、待办提取与回复草稿仅供阅读和写作参考，可能存在偏差；所有回复均须由用户核对并主动点击发送，软件不会代替用户自动外发邮件。",
      },
      {
        heading: "5. 本地数据管理与操作确认",
        body: "邮件原文、全文索引、联系人及规则均保存在你选定的本机数据目录，账户登录信息经操作系统安全机制加密保存。执行永久删除邮件、清空回收站、移除账户或清除工作空间本地数据前，界面都会提示二次确认；请妥善管理本机存储并定期备份。",
      },
      {
        heading: "6. 免责声明与版本分发",
        body: "依据 GNU AGPL-3.0-only 开源许可条款，本软件按“现状（AS IS）”免费提供，不对特定商业场景适用性或第三方邮件服务连续性作默示担保。官方 Windows 安装程序、macOS Universal DMG 与 Linux DEB / Arch 安装包 / AppImage 统一通过 GitHub Releases 分发，并附带 SHA-256 校验值；你可随时在设置中切换更新通道或关闭自动检查。",
      },
    ],
  },
  privacy: {
    title: "隐私政策",
    badge: "正式版 · V1.1",
    updatedAt: "生效日期：2026-11-28",
    sections: [
      {
        heading: "1. 本地存储与空间独立",
        body: "OmniMail 坚持数据保存在本机的原则，不部署收集用户邮件内容的自有服务端，不含遥测上报、使用数据追踪或广告追踪。每个工作空间拥有相互独立的邮件数据库与归档目录，并支持单独启用工作空间 PIN 锁。",
      },
      {
        heading: "2. 系统级登录信息加密与会话隔离",
        body: "OAuth 刷新令牌、客户端授权码及 AI API 密钥不会以明文形式保存：在 Windows 上通过 Windows DPAPI 加密保护，在 macOS 上由 macOS Keychain（钥匙串）保护，在 Linux 上通过 Freedesktop Secret Service（GNOME Keyring / KWallet）保护。Meta Muse（@muse.ai）等只读智能体邮箱会话仅保存在当前运行内存与独立临时目录中，切换工作空间、锁屏或退出应用时会立即清理。",
      },
      {
        heading: "3. 邮件安全渲染与反追踪保护",
        body: "邮件 HTML / CSS 经过净化处理后在隔离容器内渲染；默认拦截外部追踪图片与远程背景图，并在本地解析发件人验证信息以识别钓鱼风险，仅在你确认放行后按需加载外部图片。",
      },
      {
        heading: "4. 邮件翻译与 AI 隐私保护",
        body: "安装或启动本软件不会在后台上传邮件内容。仅在你主动点击翻译、调用 AI 助手或开启阅读自动摘要时，系统才会先执行本地隐私检查：自动拦截验证码与高风险敏感邮件；发送前隐藏手机号、证件号、银行卡号和访问密钥等敏感信息；默认仅发送正文，主题及联系人姓名、发送时间、优先级等字段均以你的隐私设置和确认范围为准，不上传原始邮件头或附件。",
      },
      {
        heading: "5. 网络连接说明",
        body: "除直连你配置的邮件服务器（及通过 Microsoft Graph 为 Outlook 发送邮件）外，本软件仅在触发内置翻译时请求公开翻译服务，在调用 AI 功能时直连你配置的 AI 服务地址，以及在检查更新时访问 GitHub Releases 获取版本信息与 SHA-256 校验值。",
      },
      {
        heading: "6. 数据迁移、诊断包与数据清除",
        body: "你可随时在“设置 → 存储与数据”中迁移本地数据目录、导出工作空间备份与标准 .mbox 归档，或在“隐私与安全”中清除本机缓存、索引与保存的登录信息；手动导出的故障诊断包会自动移除密码、令牌、API 密钥、邮件正文及收发件人等隐私信息。",
      },
      {
        heading: "7. Google API 有限使用合规声明（Limited Use）",
        body: "OmniMail 对从 Google API 获取信息的访问、使用及传输遵守《Google API 服务用户数据政策》（Google API Services User Data Policy，含 Limited Use 有限使用要求）。Gmail OAuth 授权请求的 openid、email、profile 与 https://mail.google.com/ 权限仅在本机用于识别账户身份以及收发和同步邮件，不经开发者服务器中转，不用于广告，也不会用于训练通用人工智能或机器学习模型；你可随时在本机清除登录信息，或前往 Google 账号权限页面撤销授权。",
      },
    ],
  },
};
