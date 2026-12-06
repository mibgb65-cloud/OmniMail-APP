package app.omnimail.android.mock

import app.omnimail.core.contract.model.AgentMailEndpointStatus
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.AutomationRule
import app.omnimail.core.contract.model.CalendarAgendaEvent
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.ContactProfile
import app.omnimail.core.contract.model.DuplicateContactCandidate
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.OutOfOfficeConfig
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.contract.model.SubscriptionSenderItem
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.contract.seed.OmniExtendedDemoSeed
import kotlinx.coroutines.flow.MutableStateFlow

/**
 * 内存响应式状态仓，支撑前端 Mock 层全部交互动作的真实状态流转。
 */
internal class MockStateStore {
    val activeWorkspaceId = MutableStateFlow(OmniDemoSeed.DEFAULT_SPACE_ID)
    val workspaces = MutableStateFlow(OmniDemoSeed.workspaces)
    val accounts = MutableStateFlow(OmniDemoSeed.accounts + vaultSeedAccounts())
    val messages = MutableStateFlow(OmniDemoSeed.messages + vaultSeedMessages())
    val drafts = MutableStateFlow<List<ComposeDraft>>(emptyList())
    val outboxJobs = MutableStateFlow(OmniExtendedDemoSeed.outboxJobs)
    val peopleThreads = MutableStateFlow(OmniExtendedDemoSeed.peopleThreads)
    val chatBubbles = MutableStateFlow(OmniExtendedDemoSeed.chatBubbles + groupSeedBubbles())
    val contacts = MutableStateFlow(OmniExtendedDemoSeed.contacts)
    val duplicates = MutableStateFlow(OmniExtendedDemoSeed.duplicateCandidates)
    val agendaEvents = MutableStateFlow(OmniExtendedDemoSeed.agendaEvents)
    val automationRules = MutableStateFlow(OmniExtendedDemoSeed.automationRules)
    val outOfOfficeMap = MutableStateFlow(
        mapOf(
            OmniDemoSeed.DEFAULT_SPACE_ID to OutOfOfficeConfig(OmniDemoSeed.DEFAULT_SPACE_ID),
            OmniDemoSeed.PERSONAL_SPACE_ID to OutOfOfficeConfig(OmniDemoSeed.PERSONAL_SPACE_ID)
        )
    )
    val subscriptions = MutableStateFlow(OmniExtendedDemoSeed.subscriptions)
    val agentStatuses = MutableStateFlow(OmniExtendedDemoSeed.agentMailEndpoints)
    val settings = MutableStateFlow(AppSettingsSnapshot())
    val encryptedSecrets = MutableStateFlow(mapOf("ai.byok.key" to "enc::local-demo-slot"))
    val lastFolderSnapshot = mutableMapOf<String, SystemFolderKind>()

    fun syncWorkspaceUnreadCounters() {
        val msgList = messages.value
        val accList = accounts.value.map { acc ->
            val unread = msgList.count {
                it.accountId == acc.id && it.folder == SystemFolderKind.INBOX && it.isUnread
            }
            acc.copy(unreadCount = unread)
        }
        accounts.value = accList
        workspaces.value = workspaces.value.map { ws ->
            val wsAccounts = accList.filter { it.spaceId == ws.id }
            ws.copy(
                accountCount = wsAccounts.size,
                unreadCount = wsAccounts.sumOf { it.unreadCount }
            )
        }
    }

    private fun vaultSeedAccounts(): List<MailAccount> = listOf(
        MailAccount(
            id = "acc-vault-icloud",
            spaceId = OmniDemoSeed.PERSONAL_SPACE_ID,
            displayName = "iCloud 私密",
            email = "luyan.vault@icloud.com",
            provider = app.omnimail.core.contract.model.MailProviderType.ICLOUD,
            authKind = app.omnimail.core.contract.model.AccountAuthKind.APP_PASSWORD,
            brandColorHex = "#0EA5E9",
            unreadCount = 2,
            statusNote = "端侧加密隔离中"
        ),
        MailAccount(
            id = "acc-vault-fastmail",
            spaceId = OmniDemoSeed.PERSONAL_SPACE_ID,
            displayName = "Fastmail",
            email = "lu@fastmail.com",
            provider = app.omnimail.core.contract.model.MailProviderType.FASTMAIL_JMAP,
            authKind = app.omnimail.core.contract.model.AccountAuthKind.JMAP_TOKEN,
            brandColorHex = "#4F46E5",
            unreadCount = 0,
            statusNote = "JMAP 实时就绪"
        )
    )

    private fun vaultSeedMessages(): List<MailMessage> = listOf(
        MailMessage(
            id = "msg-vault-1",
            threadId = "thr-vault-1",
            accountId = "acc-vault-icloud",
            spaceId = OmniDemoSeed.PERSONAL_SPACE_ID,
            senderName = "硬件密钥备份中心",
            senderEmail = "security@vault.local",
            senderAvatarText = "钥",
            senderAvatarHex = "#4F46E5",
            recipients = listOf("luyan.vault@icloud.com"),
            subject = "个人私密空间 · PGP 恢复密钥离线校验提醒",
            snippet = "独立 SQLite 库与指纹安全锁已开启，包含 -----BEGIN PRIVATE KEY----- 高敏片段将被 AI 守卫硬拦截。",
            bodyPlain = "此邮件存储于独立加密个人空间。\n-----BEGIN PRIVATE KEY-----\nLOCAL_DEMO_SENSITIVE_KEY_MATERIAL_DO_NOT_UPLOAD\n-----END PRIVATE KEY-----\nOmni AI 5步隐私守卫会自动硬拦截此邮件外发。",
            timestampEpochMs = 1796380000000L,
            timeLabel = "08:50",
            isUnread = true,
            isStarred = true,
            labels = listOf("高敏隔离"),
            attachments = listOf(
                MailAttachment("att-vault-1", "msg-vault-1", "Recovery-Audit-Note.txt", "text/plain", "4 KB", true, "本地只读安全预览")
            )
        ),
        MailMessage(
            id = "msg-notif-1",
            threadId = "thr-notif-1",
            accountId = "acc-gmail",
            spaceId = OmniDemoSeed.DEFAULT_SPACE_ID,
            folder = SystemFolderKind.NOTIFICATIONS_BOX,
            senderName = "Kotlin Weekly Digest",
            senderEmail = "newsletter@kotlinweekly.net",
            senderAvatarText = "KW",
            senderAvatarHex = "#7C3AED",
            recipients = listOf("lu.yan@gmail.com"),
            subject = "Kotlin Weekly #438 · Compose Adaptive Layouts",
            snippet = "已由本地自动化规则自动静默收纳至「通知收纳匣」，不打断主收件箱。",
            bodyPlain = "本周精选：Jetpack Compose 双栏折叠屏最佳实践与 SQLite FTS 索引调优。",
            timestampEpochMs = 1796360000000L,
            timeLabel = "07:30",
            isUnread = false,
            labels = listOf("订阅收纳")
        )
    )

    private fun groupSeedBubbles(): List<ChatBubbleMessage> = listOf(
        ChatBubbleMessage(
            id = "bub-g1",
            chatThreadId = "chat-arch-group",
            senderName = "陈默",
            isOutgoing = false,
            strippedText = "折叠屏 >=600dp 主从双栏在横屏下保持左栏列表 + 右栏实时阅读器。",
            subjectTag = "双栏架构评审",
            timeLabel = "09:05"
        )
    )
}
