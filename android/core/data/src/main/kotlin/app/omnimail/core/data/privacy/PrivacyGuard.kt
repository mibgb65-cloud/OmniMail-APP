package app.omnimail.core.data.privacy

import app.omnimail.core.contract.model.*
import java.util.concurrent.TimeUnit

object OtpExtractor {
    internal val context = Regex(
        "验证码|动态码|校验码|一次性(?:密码|口令)|密码重置|重置密码|verification\\s+code|security\\s+code|" +
            "(?:login|log[ -]in|sign[ -]in|authentication|2fa|confirmation)\\s+code|" +
            "one[ -]time|\\bOTP\\b|password\\s+reset|reset\\s+(?:your\\s+)?password",
        RegexOption.IGNORE_CASE
    )
    internal val code = Regex("(?<!\\p{Nd})\\p{Nd}{4,8}(?!\\p{Nd})")
    private val validity = Regex(
        "(\\d{1,3})\\s*(秒钟?|分钟?|小时|seconds?|secs?|minutes?|mins?|hours?|hrs?)",
        RegexOption.IGNORE_CASE
    )

    fun extract(message: MailMessage, now: Long = System.currentTimeMillis()): MailOtpSignal? {
        val text = "${message.subject}\n${message.bodyPlain}"
        val anchor = context.find(text)
        val numericCode = message.otpSignal?.code?.takeIf(code::matches) ?: anchor?.let {
            val after = text.substring(it.range.last + 1).take(96)
            val before = text.substring((it.range.first - 48).coerceAtLeast(0), it.range.first)
            code.find(after)?.value ?: code.findAll(before).lastOrNull()?.value
        } ?: return null
        val ttl = validity.find(text)?.let {
            val unit = it.groupValues[2].lowercase()
            val multiplier = when {
                unit.startsWith("h") || unit == "小时" -> 3600
                unit.startsWith("m") || unit.startsWith("分") -> 60
                else -> 1
            }
            (it.groupValues[1].toInt() * multiplier).coerceIn(1, 86_400)
        } ?: message.otpSignal?.expiresInSeconds?.coerceIn(0, 86_400) ?: 300
        val elapsed = TimeUnit.MILLISECONDS.toSeconds((now - message.timestampEpochMs).coerceAtLeast(0))
        val remaining = if (message.otpSignal?.isExpired == true) 0 else (ttl - elapsed).coerceAtLeast(0).toInt()
        return MailOtpSignal(numericCode, message.otpSignal?.issuer ?: message.senderName, remaining, remaining == 0)
    }
}

object PrivacyGuard {
    private val redactionDocumentation = Regex(
        """验证码(?:默认打码为\s+\[REDACTED_CODE]|执行\s+\[REDACTED_CODE]\s+脱敏)"""
    )
    private val pem = Regex("-----BEGIN [A-Z0-9 ]{0,60}PRIVATE KEY(?: BLOCK)?-----", RegexOption.IGNORE_CASE)
    private val secretAssignment = Regex(
        """(?i)\b(?:api[_-]?key|access[_-]?token|client[_-]?secret|password)\s*[:=]\s*["']?\S{8,}"""
    )
    private val separatedCode = Regex("(?<!\\p{Nd})\\p{Nd}(?:[\\s\\-\\u00a0]*\\p{Nd}){3,7}(?!\\p{Nd})")
    private val url = Regex("""(?i)https?://[^\s<>'"]+""")

    fun audit(message: MailMessage, allowSoftOtpRedaction: Boolean = false): AiPrivacyAuditResult {
        // 分级判断先于任何裁剪，覆盖主题、正文、预览与附件元数据。
        val metadata = listOf(message.subject, message.snippet, message.senderEmail, message.senderName) +
            message.attachments.map { it.fileName }
        val text = "${message.subject}\n${message.bodyPlain}"
        val inspected = metadata + message.bodyPlain
        if (message.folder in setOf(SystemFolderKind.TRASH, SystemFolderKind.SPAM) ||
            message.securityLevel == SecurityBannerLevel.PHISHING_RISK) return hard("垃圾邮件或高危钓鱼邮件禁止外发")
        if (inspected.any { pem.containsMatchIn(it) || secretAssignment.containsMatchIn(it) })
            return hard("邮件包含私钥或高风险凭据，禁止外发")
        val otp = message.otpSignal
        // 只排除明确描述占位符的文案；存在真实数字候选或其他验证码语境时照常拦截。
        val sensitive = otp != null || inspected.any {
            OtpExtractor.context.containsMatchIn(redactionDocumentation.replace(it, ""))
        } ||
            (inspected.any(redactionDocumentation::containsMatchIn) && inspected.any(separatedCode::containsMatchIn))
        if (!sensitive) return AiPrivacyAuditResult(
            PrivacyGuardDecision.ALLOWED, url.replace(text, "[REDACTED_LINK]"), "通过本地安全审计"
        )
        if (!allowSoftOtpRedaction) return AiPrivacyAuditResult(
            PrivacyGuardDecision.SOFT_REDACTED_OTP, "", "验证码或重置邮件默认不外发"
        )
        var sanitized = url.replace(text, "[REDACTED_LINK]")
        otp?.code?.takeIf { it.isNotBlank() }?.let { sanitized = sanitized.replace(it, "[REDACTED_CODE]") }
        sanitized = separatedCode.replace(sanitized, "[REDACTED_CODE]")
        return AiPrivacyAuditResult(PrivacyGuardDecision.SOFT_REDACTED_OTP, sanitized, "验证码和链接已脱敏")
    }

    private fun hard(reason: String) =
        AiPrivacyAuditResult(PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE, "", reason)
}
