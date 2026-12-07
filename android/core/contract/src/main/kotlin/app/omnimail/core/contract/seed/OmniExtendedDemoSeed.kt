package app.omnimail.core.contract.seed

import app.omnimail.core.contract.model.AgentMailEndpointStatus
import app.omnimail.core.contract.model.AutomationRule
import app.omnimail.core.contract.model.CalendarAgendaEvent
import app.omnimail.core.contract.model.CalendarSourceKind
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.contract.model.ChatConversationKind
import app.omnimail.core.contract.model.ContactProfile
import app.omnimail.core.contract.model.DuplicateContactCandidate
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SubscriptionSenderItem

object OmniExtendedDemoSeed {
    private const val SPACE = OmniDemoSeed.DEFAULT_SPACE_ID

    val outboxJobs: List<OutboxJob> = listOf(
        OutboxJob("job-1", SPACE, "acc-gmail", "zhixia.lin@design.studio", "Re: OmniMail 2.0 移动端统一首页走查", OutboxJobState.QUEUED_UNDOABLE, "刚刚", undoRemainingSeconds = 8),
        OutboxJob("job-2", SPACE, "acc-outlook", "team@omnimail.dev", "周五版本发布检查清单", OutboxJobState.SCHEDULED, "09:15", scheduledLabel = "明早 09:00 定时投递"),
        OutboxJob("job-3", SPACE, "acc-corp", "ops@core.omnimail.org", "自建邮局证书轮换回执", OutboxJobState.FAILED_RETRYABLE, "08:30", diagnosticMessage = "SMTP 535 认证受阻 · 授权码已过期，点击更新后重发")
    )

    val peopleThreads: List<PeopleChatThread> = listOf(
        PeopleChatThread(
            id = "chat-lin",
            spaceId = SPACE,
            title = "林知夏",
            primaryEmail = "zhixia.lin@design.studio",
            avatarText = "林",
            avatarHex = "#2563EB",
            kind = ChatConversationKind.DIRECT,
            lastMessagePreview = "请中午前确认 24dp 毛玻璃底栏交互参数，PDF 已附。",
            timeLabel = "09:38",
            unreadCount = 2,
            isVip = true,
            mergedAliases = listOf("zhixia@figma-partner.io")
        ),
        PeopleChatThread(
            id = "chat-arch-group",
            spaceId = SPACE,
            title = "移动端架构组 · 4 人讨论",
            primaryEmail = "arch@omnimail.dev",
            avatarText = "架",
            avatarHex = "#4F46E5",
            kind = ChatConversationKind.GROUP_DISCUSSION,
            lastMessagePreview = "陈默：折叠屏 >=600dp 主从双栏在横屏下保持 340dp 左栏。",
            timeLabel = "09:05",
            unreadCount = 1,
            participantCount = 4
        ),
        PeopleChatThread(
            id = "chat-digest",
            spaceId = SPACE,
            title = "通知与订阅收纳",
            primaryEmail = "noreply@github.com",
            avatarText = "订",
            avatarHex = "#0EA5E9",
            kind = ChatConversationKind.SUBSCRIPTION_DIGEST,
            lastMessagePreview = "已静默折叠 14 封构建通知与开源周报",
            timeLabel = "08:20",
            unreadCount = 0
        )
    )

    val chatBubbles: List<ChatBubbleMessage> = listOf(
        ChatBubbleMessage("bub-1", "chat-lin", "林知夏", false, "早！我刚把 OmniMail-Mobile.fig 的 44 个浅/深双模变量全部对齐了。", "移动端组件定稿", "09:32"),
        ChatBubbleMessage("bub-2", "chat-lin", "陆砚（我）", true, "收到，我这边正在搭 Android 原生 Compose 令牌层，3 层材质直接映射。", "移动端组件定稿", "09:35"),
        ChatBubbleMessage("bub-3", "chat-lin", "林知夏", false, "太好了，规范清单 PDF 我附在这封信里了，已自动剥离历史签名引用。", "移动端组件定稿", "09:38", hasQuotedOriginal = true, attachmentNames = listOf("OmniMail-Mobile-DesignSpec-v2.pdf"))
    )

    val contacts: List<ContactProfile> = listOf(
        ContactProfile("cnt-1", SPACE, "林知夏", "Design Studio", "zhixia.lin@design.studio", listOf("zhixia@figma-partner.io"), "林", "#2563EB", isVip = true, interactionCount = 46, lastContactLabel = "今天 09:38"),
        ContactProfile("cnt-2", SPACE, "陈默", "OmniMail Infra", "chen.mo@omnimail.dev", emptyList(), "陈", "#15803D", isVip = true, interactionCount = 31, lastContactLabel = "昨天"),
        ContactProfile("cnt-3", SPACE, "周予安", "Security Lab", "yuan.zhou@sec.example", listOf("yuan.zhou+audit@sec.example"), "周", "#4F46E5", isVip = false, interactionCount = 12, lastContactLabel = "3 天前"),
        ContactProfile("cnt-4", SPACE, "推广营销群发源", "Ad Network", "promo@spam-mailer.example", emptyList(), "广", "#BE123C", isBlocked = true, interactionCount = 3, lastContactLabel = "已拉黑拦截")
    )

    val duplicateCandidates: List<DuplicateContactCandidate> = listOf(
        DuplicateContactCandidate(
            groupId = "dup-lin",
            primaryName = "林知夏",
            emails = listOf("zhixia.lin@design.studio", "lin.zhixia+mobile@design.studio"),
            reason = "同名且匹配 +alias 域名规则",
            contactIds = listOf("cnt-1")
        )
    )

    val agendaEvents: List<CalendarAgendaEvent> = listOf(
        CalendarAgendaEvent("evt-201", SPACE, "移动端 UI 走查与联调评审", "2026-12-04", "14:30", "15:15", "线上会议室", "zhixia.lin@design.studio", CalendarSourceKind.ICS_INVITE, RsvpStatus.PENDING, "msg-101"),
        CalendarAgendaEvent("evt-202", SPACE, "SQLite FTS5 与隐私守卫代码合入窗口", "2026-12-04", "16:00", "16:45", "研发频道 #core", "chen.mo@omnimail.dev", CalendarSourceKind.AI_EXTRACTED, RsvpStatus.ACCEPTED, "msg-102"),
        CalendarAgendaEvent("evt-203", SPACE, "本地加密备份月度演练", "2026-12-05", "10:00", "10:30", "本地提醒", "luyan@omnimail.dev", CalendarSourceKind.LOCAL_MANUAL, RsvpStatus.ACCEPTED)
    )

    val automationRules: List<AutomationRule> = listOf(
        AutomationRule("rule-1", SPACE, "VIP 设计评审置顶高亮", "发件人属于 VIP 或包含 @design.studio", "标记重要 + 推送高优无正文通知", 1, true, 19),
        AutomationRule("rule-2", SPACE, "开源通知与订阅自动入匣", "含 List-Unsubscribe 头或来自 notifications@github.com", "归入通知收纳匣 + 免打扰", 2, true, 84),
        AutomationRule("rule-3", SPACE, "电子发票附件自动归档", "主题含「发票 / Invoice」且带 PDF 附件", "添加标签「财务归档」并缓存本地附件", 3, true, 7)
    )

    val subscriptions: List<SubscriptionSenderItem> = listOf(
        SubscriptionSenderItem("sub-1", "Kotlin Weekly Digest", "newsletter@kotlinweekly.net", 4, true, true),
        SubscriptionSenderItem("sub-2", "GitHub Actions CI Bot", "ci-noreply@github.com", 38, true, true),
        SubscriptionSenderItem("sub-3", "SaaS Cloud Promo", "marketing@cloud-vendor.io", 12, true, false)
    )

    val agentMailEndpoints: List<AgentMailEndpointStatus> = listOf(
        AgentMailEndpointStatus("ag-wb", "WorkBuddy Agent 邮箱", "luyan.agent@workbuddy.ai", "原生 REST · 独立凭据槽", 18, 100, true),
        AgentMailEndpointStatus("ag-muse", "Meta Muse Mail", "luyan@muse.ai", "内存只读会话 · 锁屏即毁", 0, 50, false)
    )
}
