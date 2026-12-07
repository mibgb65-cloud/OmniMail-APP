package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.AccountAuthKind
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.MailProviderType.*
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.security.InputBoundaryValidator
import java.util.Locale

object ProviderCatalog {
    val presets: List<MailProviderPreset> = MailProviderType.entries.map { type ->
        val base = OmniDemoSeed.providerPresets.firstOrNull { it.type == type }
            ?: MailProviderPreset(type, type.name, "#475569", AccountAuthKind.APP_PASSWORD, imapHost = "", smtpHost = "")
        when (type) {
            GMAIL -> base.copy(imapHost = "imap.gmail.com", smtpHost = "smtp.gmail.com",
                authKind = AccountAuthKind.APP_PASSWORD, smtpPort = 465, supportsOAuth = true,
                note = "支持 16 位应用专用密码（自动删除分隔空格）")
            OUTLOOK -> base.copy(imapHost = "outlook.office365.com", smtpHost = "smtp.office365.com",
                authKind = AccountAuthKind.OAUTH2_PKCE, smtpPort = 587, supportsOAuth = true,
                note = "Exchange IMAP / SMTP OAuth2；Graph HTTPS 备选通道需单独授权")
            QQ -> base.copy(imapHost = "imap.qq.com", smtpHost = "smtp.qq.com")
            NETEASE_163 -> base.copy(imapHost = "imap.163.com", smtpHost = "smtp.163.com",
                note = "支持 163、126、yeah.net；发送 RFC2971 ID")
            ICLOUD -> base.copy(imapHost = "imap.mail.me.com", smtpHost = "smtp.mail.me.com", smtpPort = 587)
            YAHOO -> base.copy(imapHost = "imap.mail.yahoo.com", smtpHost = "smtp.mail.yahoo.com")
            YANDEX -> base.copy(imapHost = "imap.yandex.com", smtpHost = "smtp.yandex.com")
            NAVER -> base.copy(imapHost = "imap.naver.com", smtpHost = "smtp.naver.com", smtpPort = 465)
            LINUX_DO -> base.copy(imapHost = "mail.linux.do", smtpHost = "smtp.linux.do", smtpPort = 465,
                note = "Linux.do 社区标准 IMAP / SMTP")
            FASTMAIL_JMAP -> base.copy(imapHost = "api.fastmail.com", imapPort = 443, smtpHost = "",
                authKind = AccountAuthKind.JMAP_TOKEN, supportsJmap = true, note = "Fastmail / 自定义 JMAP Session")
            CUSTOM_IMAP -> base.copy(imapHost = "", smtpHost = "", note = "需确认企业 IMAP / SMTP 主机")
            WORKBUDDY_AGENT, MUSE_MAIL -> base.copy(imapHost = "", smtpHost = "",
                authKind = AccountAuthKind.AGENT_SESSION, note = "独立智能体邮箱接口")
        }
    }

    val connectablePresets: List<MailProviderPreset> =
        presets.filterNot { it.type in setOf(WORKBUDDY_AGENT, MUSE_MAIL) }

    fun detect(email: String): MailProviderType {
        require(InputBoundaryValidator.email(email)) { "邮箱地址格式无效" }
        return when (domain(email)) {
            "gmail.com", "googlemail.com" -> GMAIL
            "outlook.com", "hotmail.com", "live.com", "msn.com" -> OUTLOOK
            "qq.com", "foxmail.com" -> QQ
            "163.com", "126.com", "yeah.net" -> NETEASE_163
            "icloud.com", "me.com", "mac.com" -> ICLOUD
            "yahoo.com", "ymail.com", "yahoo.co.jp" -> YAHOO
            "yandex.com", "yandex.ru", "ya.ru" -> YANDEX
            "naver.com" -> NAVER
            "linux.do" -> LINUX_DO
            "fastmail.com", "fastmail.fm" -> FASTMAIL_JMAP
            else -> CUSTOM_IMAP
        }
    }

    fun preset(type: MailProviderType, email: String): MailProviderPreset {
        val base = presets.first { it.type == type }
        val domain = domain(email)
        return if (type == NETEASE_163 && domain in setOf("126.com", "yeah.net"))
            base.copy(imapHost = "imap.$domain", smtpHost = "smtp.$domain") else base
    }

    fun normalizeSecret(type: MailProviderType, secret: String): String {
        val trimmed = secret.trim()
        val stripSpaces = type in setOf(GMAIL, YAHOO, YANDEX, QQ, NETEASE_163) && !isOAuthBearerLike(trimmed)
        val normalized = if (stripSpaces) trimmed.replace(" ", "") else trimmed
        InputBoundaryValidator.requireSecret(normalized)
        if (type == GMAIL && !isOAuthBearerLike(normalized)) {
            require(normalized.matches(Regex("[A-Za-z0-9]{16}"))) {
                "Gmail 应用专用密码应为 16 位（或使用有效 OAuth2 访问令牌）"
            }
        }
        return normalized
    }

    private fun domain(email: String) = email.substringAfter('@').trimEnd('.').lowercase(Locale.ROOT)
}
