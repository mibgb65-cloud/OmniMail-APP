package app.omnimail.core.contract.seed

import app.omnimail.core.contract.model.AccountAuthKind
import app.omnimail.core.contract.model.CalendarInviteCard
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailOtpSignal
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.contract.model.WorkspaceProfile

object OmniDemoSeed {
    const val DEFAULT_SPACE_ID = "space-work"
    const val PERSONAL_SPACE_ID = "space-vault"

    val workspaces: List<WorkspaceProfile> = listOf(
        WorkspaceProfile(
            id = DEFAULT_SPACE_ID,
            name = "工作空间",
            subtitle = "4 个邮箱实时同步 · 本地加密",
            accentHex = "#2563EB",
            isPrivateVault = false,
            biometricLockEnabled = true,
            accountCount = 4,
            unreadCount = 28,
            localCacheMegabytes = 184
        ),
        WorkspaceProfile(
            id = PERSONAL_SPACE_ID,
            name = "个人私密空间",
            subtitle = "独立 SQLite 库 · 指纹/面容隔离",
            accentHex = "#4F46E5",
            isPrivateVault = true,
            biometricLockEnabled = true,
            accountCount = 2,
            unreadCount = 5,
            localCacheMegabytes = 62
        )
    )

    val providerPresets: List<MailProviderPreset> = listOf(
        MailProviderPreset(MailProviderType.GMAIL, "Gmail", "#EA4335", AccountAuthKind.OAUTH2_PKCE, "imap.gmail.com", 993, "smtp.gmail.com", 465, supportsOAuth = true, note = "PKCE OAuth2 / 16 位应用专用密码"),
        MailProviderPreset(MailProviderType.OUTLOOK, "Outlook / Microsoft 365", "#0078D4", AccountAuthKind.OAUTH2_PKCE, "outlook.office365.com", 993, "smtp.office365.com", 587, supportsOAuth = true, note = "Exchange IMAP + Graph 发信回退"),
        MailProviderPreset(MailProviderType.QQ, "QQ / Foxmail 邮箱", "#F59E0B", AccountAuthKind.APP_PASSWORD, "imap.qq.com", 993, "smtp.qq.com", 465, note = "16 位 IMAP/SMTP 授权码"),
        MailProviderPreset(MailProviderType.NETEASE_163, "网易 163 / 126", "#DC2626", AccountAuthKind.APP_PASSWORD, "imap.163.com", 993, "smtp.163.com", 465, note = "自动附带 RFC2971 ID 握手"),
        MailProviderPreset(MailProviderType.ICLOUD, "Apple iCloud Mail", "#0EA5E9", AccountAuthKind.APP_PASSWORD, "imap.mail.me.com", 993, "smtp.mail.me.com", 587, note = "App 专用密码接入"),
        MailProviderPreset(MailProviderType.FASTMAIL_JMAP, "Fastmail / 通用 JMAP", "#4F46E5", AccountAuthKind.JMAP_TOKEN, "api.fastmail.com", 443, "api.fastmail.com", 443, supportsJmap = true, note = "JMAP Session + SSE 实时推送"),
        MailProviderPreset(MailProviderType.YAHOO, "Yahoo Mail", "#7C3AED", AccountAuthKind.APP_PASSWORD, "imap.mail.yahoo.com", 993, "smtp.mail.yahoo.com", 465),
        MailProviderPreset(MailProviderType.YANDEX, "Yandex Mail", "#EF4444", AccountAuthKind.APP_PASSWORD, "imap.yandex.com", 993, "smtp.yandex.com", 465),
        MailProviderPreset(MailProviderType.NAVER, "Naver Mail", "#16A34A", AccountAuthKind.APP_PASSWORD, "imap.naver.com", 993, "smtp.naver.com", 465, note = "支持 465 SSL/TLS 与 587 STARTTLS"),
        MailProviderPreset(MailProviderType.LINUX_DO, "Linux.do 社区邮箱", "#0F766E", AccountAuthKind.APP_PASSWORD, "mail.linux.do", 993, "smtp.linux.do", 465, note = "社区专属邮局 (@linux.do)"),
        MailProviderPreset(MailProviderType.CUSTOM_IMAP, "自建邮局 / 企业 IMAP", "#141E2E", AccountAuthKind.APP_PASSWORD, "mail.example.org", 993, "mail.example.org", 465, note = "智能端口探测与 TLS 指纹校验")
    )

    val accounts: List<MailAccount> = listOf(
        MailAccount("acc-gmail", DEFAULT_SPACE_ID, "Gmail", "lu.yan@gmail.com", MailProviderType.GMAIL, AccountAuthKind.OAUTH2_PKCE, "#EA4335", 12, SyncHealthState.HEALTHY, "IDLE 实时连接"),
        MailAccount("acc-outlook", DEFAULT_SPACE_ID, "Outlook", "luyan@omnimail.dev", MailProviderType.OUTLOOK, AccountAuthKind.OAUTH2_PKCE, "#0078D4", 9, SyncHealthState.HEALTHY, "Graph 发信就绪"),
        MailAccount("acc-qq", DEFAULT_SPACE_ID, "QQ", "8492013@qq.com", MailProviderType.QQ, AccountAuthKind.APP_PASSWORD, "#F59E0B", 7, SyncHealthState.HEALTHY, "本地加密就绪"),
        MailAccount("acc-corp", DEFAULT_SPACE_ID, "自建邮局", "ops@core.omnimail.org", MailProviderType.CUSTOM_IMAP, AccountAuthKind.APP_PASSWORD, "#4F46E5", 0, SyncHealthState.DEGRADED, "授权码待更新")
    )

    val messages: List<MailMessage> = listOf(
        MailMessage(
            id = "msg-101",
            threadId = "thr-101",
            accountId = "acc-gmail",
            spaceId = DEFAULT_SPACE_ID,
            senderName = "林知夏 · Figma",
            senderEmail = "zhixia.lin@design.studio",
            senderAvatarText = "林",
            senderAvatarHex = "#2563EB",
            recipients = listOf("lu.yan@gmail.com"),
            subject = "OmniMail 2.0 移动端统一首页走查与组件定稿",
            snippet = "新版跨端统一收件箱的阴影层级与品牌图标已对齐桌面端，请中午前确认 24dp 毛玻璃底栏交互参数。",
            bodyPlain = "知夏同步：\n1. 移动端画板 00-14 已冻结 44 个 W3C DTCG 双模语义令牌，浅色与深色模式 100% 映射。\n2. 请重点走查统一收件箱顶栏空间切换器、底部 24dp 毛玻璃悬浮胶囊坞以及折叠屏 >=600dp 双栏分屏边界。\n3. 附件已附上最新设计规范校对清单 PDF，确认无误后今日即可锁定评审。",
            bodyHtml = """<div><p><strong>知夏同步（OmniMail 2.0 移动端走查清单）：</strong></p><ul><li><strong>双模语义令牌</strong>：画板 <code>00-14</code> 已冻结 44 个 W3C DTCG 令牌，浅色与深色模式 100% 映射。</li><li><strong>空间材质与双栏</strong>：请重点走查顶栏空间切换器、底部 <code>24dp</code> 悬浮胶囊导航坞及折叠屏 <code>&gt;=600dp</code> 双栏主从边界。</li><li><strong>评审交付物</strong>：下方已附最新设计规范清单与 DTCG JSON 源文件。</li></ul><blockquote>本地沙盒阅读器已自动适配当前主题排印，并静默拦截邮件内嵌追踪信标。</blockquote><img src="https://track.design.studio/pixel-1.gif" alt="" /><img src="https://track.design.studio/pixel-2.gif" alt="" /></div>""",
            translatedParagraphs = listOf(
                "Zhixia Update: Mobile boards 00-14 have frozen 44 W3C DTCG dual-mode semantic tokens.",
                "Please verify the workspace header switcher, 24dp frosted bottom dock, and >=600dp dual-pane split layout."
            ),
            timestampEpochMs = 1796383080000L,
            timeLabel = "09:38",
            isUnread = true,
            isStarred = true,
            isVip = true,
            labels = listOf("设计评审", "VIP"),
            attachments = listOf(
                MailAttachment("att-1", "msg-101", "OmniMail-Mobile-DesignSpec-v2.pdf", "application/pdf", "2.4 MB", true, "共 15 页 · 含 44 项令牌映射表"),
                MailAttachment("att-2", "msg-101", "OmniMail-Tokens-DTCG.json", "application/json", "48 KB", true, "W3C DTCG 标准 JSON 导出")
            ),
            securityLevel = SecurityBannerLevel.TRACKER_BLOCKED,
            blockedTrackersCount = 2,
            aiSummaryBullets = listOf("已冻结 44 个跨端双模令牌，需中午前确认首页与毛玻璃底栏定稿", "附带 v2 设计规范 PDF 与 DTCG 令牌文件供核验"),
            aiQuickReplies = listOf("已核对 44 个令牌与底栏间距，同意定稿推进", "下午评审会我们同步折叠屏双栏细节"),
            inviteCard = CalendarInviteCard("evt-201", "移动端 UI 走查与联调评审", "今日 14:30 - 15:15", "线上会议室 · 本地加密日历", "zhixia.lin@design.studio", rsvpStatus = RsvpStatus.PENDING)
        ),
        MailMessage(
            id = "msg-102",
            threadId = "thr-102",
            accountId = "acc-outlook",
            spaceId = DEFAULT_SPACE_ID,
            senderName = "GitHub Notifications",
            senderEmail = "notifications@github.com",
            senderAvatarText = "GH",
            senderAvatarHex = "#141E2E",
            recipients = listOf("luyan@omnimail.dev"),
            subject = "[OmniMail] PR #418 Local-First SQLite FTS5 检索与隐私守卫待合并审批",
            snippet = "核心单测已全部通过，5 步 PrivacyGuard 默认拦截 PEM 私钥并对验证码执行 [REDACTED_CODE] 脱敏。",
            bodyPlain = "PR #418 已完成 CI 验证：\n- Room 本地数据库与全文检索在毫秒内返回跨邮箱命中结果。\n- AI 请求发出前强制通过 5 步隐私守卫，验证码默认打码为 [REDACTED_CODE]。\n请确认合并窗口。",
            timestampEpochMs = 1796381400000L,
            timeLabel = "09:12",
            isUnread = true,
            isStarred = false,
            labels = listOf("研发", "待审批"),
            attachments = listOf(
                MailAttachment("att-4", "msg-102", "PR-418-PrivacyGuard-Benchmark.txt", "text/plain", "12 KB", false, "点击按需拉取并加密缓存至本地空间", "sandbox:418:0")
            ),
            aiSummaryBullets = listOf("PR #418 单测全部通过，FTS 检索与 5 步隐私守卫验证就绪", "等待主程审批合并窗口"),
            aiQuickReplies = listOf("LGTM，验证通过可合入开发分支", "稍后复核一下加密凭据盒边界单测")
        ),
        MailMessage(
            id = "msg-103",
            threadId = "thr-103",
            accountId = "acc-qq",
            spaceId = DEFAULT_SPACE_ID,
            senderName = "Cloudflare 安全中心",
            senderEmail = "noreply@notify.cloudflare.com",
            senderAvatarText = "CF",
            senderAvatarHex = "#F59E0B",
            recipients = listOf("8492013@qq.com"),
            subject = "您的 OmniMail 开发者控制台登录验证码：482916",
            snippet = "本次登录验证码为 482916，5 分钟内有效。请勿将此验证码泄露给他人。",
            bodyPlain = "您好，您正在执行敏感安全操作，本次动态验证码为 482916（5 分钟内有效）。若非本人操作请立即检查账户安全。",
            timestampEpochMs = 1796379600000L,
            timeLabel = "08:45",
            isUnread = true,
            otpSignal = MailOtpSignal(code = "482916", issuer = "Cloudflare", expiresInSeconds = 265),
            labels = listOf("验证码"),
            aiSummaryBullets = listOf("包含 Cloudflare 登录动态验证码，已触发软拦截脱敏保护")
        ),
        MailMessage(
            id = "msg-104",
            threadId = "thr-104",
            accountId = "acc-outlook",
            spaceId = DEFAULT_SPACE_ID,
            senderName = "陈默 · 基础设施组",
            senderEmail = "chen.mo@omnimail.dev",
            senderAvatarText = "陈",
            senderAvatarHex = "#15803D",
            recipients = listOf("luyan@omnimail.dev"),
            subject = "Q2 基础设施账单核对：零云端中转节省 100% 存储成本",
            snippet = "核对回单已加密缓存在本地工作空间，可随时离线查阅 PDF 原件。",
            bodyPlain = "本季度由于全部邮件与索引均保存在用户终端本地空间，服务端零邮件存储开销。电子账单原件已附在邮件内。",
            timestampEpochMs = 1796300400000L,
            timeLabel = "昨天",
            isUnread = false,
            isStarred = true,
            attachments = listOf(
                MailAttachment("att-3", "msg-104", "Q2-Infra-ZeroCloud-Audit.pdf", "application/pdf", "860 KB", true, "零云端邮件中转成本核对单")
            ),
            labels = listOf("财务归档")
        )
    )
}
