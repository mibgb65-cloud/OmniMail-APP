package app.omnimail.android.mock

import app.omnimail.core.contract.model.AiCitationAnswer
import app.omnimail.core.contract.model.AiPrivacyAuditResult
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.repository.AiAssistantRepository
import app.omnimail.core.contract.repository.CalendarRulesRepository
import app.omnimail.core.contract.repository.ComposeOutboxRepository
import app.omnimail.core.contract.repository.MailRepository
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.repository.PeopleContactsRepository
import app.omnimail.core.contract.repository.SettingsSecurityRepository
import app.omnimail.core.contract.repository.WorkspaceAccountRepository

internal class MockAiAssistantRepository(
    private val store: MockStateStore
) : AiAssistantRepository {

    private val hardSensitiveMarkers = listOf("BEGIN PRIVATE KEY", "助记词", "恢复密钥", "身份证号", "银行卡")
    private val otpRegex = Regex("\\b\\d{6}\\b")

    override fun auditMailPrivacy(
        message: MailMessage,
        allowSoftOtpRedaction: Boolean
    ): AiPrivacyAuditResult {
        val raw = "${message.subject}\n${message.bodyPlain}"
        if (hardSensitiveMarkers.any { raw.contains(it, ignoreCase = true) }) {
            return AiPrivacyAuditResult(
                decision = PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE,
                sanitizedText = "",
                reason = "5步 PrivacyGuard 第 2 步命中私钥/高敏凭据指纹，已硬拦截外发云端"
            )
        }
        val hasOtp = message.otpSignal != null || otpRegex.containsMatchIn(raw)
        if (hasOtp) {
            val redacted = otpRegex.replace(raw, "[REDACTED_CODE]")
            return AiPrivacyAuditResult(
                decision = PrivacyGuardDecision.SOFT_REDACTED_OTP,
                sanitizedText = redacted,
                reason = if (allowSoftOtpRedaction) {
                    "已将一次性动态验证码自动打码为 [REDACTED_CODE] 后安全推理"
                } else {
                    "检测到动态验证码，已启用 [REDACTED_CODE] 端侧脱敏保护"
                }
            )
        }
        return AiPrivacyAuditResult(
            decision = PrivacyGuardDecision.ALLOWED,
            sanitizedText = raw,
            reason = "通过 5 步本地隐私守卫校验（无私钥/令牌/验证码泄露风险）"
        )
    }

    override suspend fun summarizeMessage(
        message: MailMessage,
        allowSoftOtpRedaction: Boolean
    ): List<String> {
        val audit = auditMailPrivacy(message, allowSoftOtpRedaction)
        if (audit.decision == PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE) {
            return listOf("已由本地 PrivacyGuard 硬拦截：邮件含私钥/高敏凭据，禁止发送至外部模型。")
        }
        if (message.aiSummaryBullets.isNotEmpty()) return message.aiSummaryBullets
        return listOf(
            "核心议题：${message.subject}",
            "发件摘要：${message.snippet.replace(otpRegex, "[REDACTED_CODE]")}"
        )
    }

    override suspend fun translateMessage(
        message: MailMessage,
        targetLanguage: String
    ): List<String> {
        if (message.translatedParagraphs.isNotEmpty()) return message.translatedParagraphs
        return message.bodyPlain
            .split("\n")
            .filter { it.isNotBlank() }
            .map { line -> "[双语译文 · $targetLanguage] ${otpRegex.replace(line, "[REDACTED_CODE]")}" }
    }

    override suspend fun askAcrossMailbox(spaceId: String, question: String): AiCitationAnswer {
        val q = question.trim()
        val spaceMsgs = store.messages.value.filter { it.spaceId == spaceId }
        val matched = spaceMsgs.filter {
            q.isBlank() || it.subject.contains(q, true) || it.bodyPlain.contains(q, true) ||
                it.senderName.contains(q, true) || it.labels.any { tag -> q.contains(tag, true) }
        }.ifEmpty { spaceMsgs.take(2) }

        val safeItems = matched.filter {
            auditMailPrivacy(it, allowSoftOtpRedaction = true).decision != PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE
        }
        val cited = safeItems.map { "${it.senderName}《${it.subject}》" }
        val summaryLines = safeItems.joinToString("\n") { msg ->
            "• **${msg.senderName}**（${msg.timeLabel}）：${otpRegex.replace(msg.snippet, "[REDACTED_CODE]")}"
        }.ifBlank { "• 当前空间命中高敏保护邮件，已拒绝外传正文。" }

        return AiCitationAnswer(
            query = q.ifBlank { "今日待办与跨邮箱重点汇总" },
            answerMarkdown = "已在本机 SQLite FTS 索引检索 ${spaceMsgs.size} 封邮件并执行脱敏：\n$summaryLines",
            citedSubjects = cited,
            privacyAudit = AiPrivacyAuditResult(
                decision = PrivacyGuardDecision.SOFT_REDACTED_OTP,
                sanitizedText = summaryLines,
                reason = "跨邮箱问答已完成本地脱敏：高敏私钥硬拦截，动态验证码替换为 [REDACTED_CODE]"
            )
        )
    }

    override suspend fun refineDraftBody(originalDraft: String, tone: DraftTonePreset): String {
        val base = originalDraft.trim().ifBlank { "您好，相关材料我已核对完毕，请确认下一步安排。" }
        return when (tone) {
            DraftTonePreset.CONCISE -> "【精简结论】$base（请于今日确认，谢谢）"
            DraftTonePreset.POLITE -> "您好，\n\n感谢来信同步。$base\n如有任何调整建议欢迎随时沟通，祝工作顺利！"
            DraftTonePreset.FORMAL -> "尊敬的合作伙伴：\n\n现就相关事项正式回复如下：$base\n特此函告，敬请查收。"
            DraftTonePreset.BILINGUAL -> "$base\n\n[EN] Thank you for the update. We have reviewed the details and confirmed the next steps."
        }
    }
}

/**
 * 独立可插拔 Mock 数据仓库集合，默认支撑全套前端高保真交互，联调时可一键替换为 `:core:data` 实现。
 */
class MockOmniMailRepositoryBundle : OmniMailRepositoryBundle {
    private val store = MockStateStore()

    override val workspaceAccounts: WorkspaceAccountRepository = MockWorkspaceAccountRepository(store)
    override val mail: MailRepository = MockMailRepository(store)
    override val composeOutbox: ComposeOutboxRepository = MockComposeOutboxRepository(store)
    override val peopleContacts: PeopleContactsRepository = MockPeopleContactsRepository(store)
    override val calendarRules: CalendarRulesRepository = MockCalendarRulesRepository(store)
    override val aiAssistant: AiAssistantRepository = MockAiAssistantRepository(store)
    override val settingsSecurity: SettingsSecurityRepository = MockSettingsSecurityRepository(store)
}
