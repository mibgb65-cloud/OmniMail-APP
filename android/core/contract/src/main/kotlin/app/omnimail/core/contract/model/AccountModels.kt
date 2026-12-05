package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class ThemeMode { SYSTEM, LIGHT, DARK }

@Serializable
enum class RefreshRatePolicy { ADAPTIVE_LTPO, HIGH_MAX, STANDARD_60 }

@Serializable
enum class DefaultInboxView { UNIFIED, PEOPLE_CHAT }

@Serializable
enum class ProxyMode { SYSTEM, CUSTOM, DIRECT }

@Serializable
enum class MailProviderType {
    GMAIL,
    OUTLOOK,
    QQ,
    NETEASE_163,
    ICLOUD,
    YAHOO,
    YANDEX,
    NAVER,
    LINUX_DO,
    FASTMAIL_JMAP,
    CUSTOM_IMAP,
    WORKBUDDY_AGENT,
    MUSE_MAIL
}

@Serializable
enum class AccountAuthKind { OAUTH2_PKCE, APP_PASSWORD, JMAP_TOKEN, AGENT_SESSION }

@Serializable
enum class SyncHealthState { HEALTHY, SYNCING, OFFLINE_CACHED, AUTH_EXPIRED, DEGRADED }

@Serializable
data class WorkspaceProfile(
    val id: String,
    val name: String,
    val subtitle: String,
    val accentHex: String,
    val isPrivateVault: Boolean = false,
    val biometricLockEnabled: Boolean = false,
    val accountCount: Int = 0,
    val unreadCount: Int = 0,
    val localCacheMegabytes: Int = 0
)

@Serializable
data class MailProviderPreset(
    val type: MailProviderType,
    val displayName: String,
    val badgeColorHex: String,
    val authKind: AccountAuthKind,
    val imapHost: String,
    val imapPort: Int = 993,
    val smtpHost: String,
    val smtpPort: Int = 465,
    val supportsOAuth: Boolean = false,
    val supportsJmap: Boolean = false,
    val note: String = ""
)

@Serializable
data class MailAccount(
    val id: String,
    val spaceId: String,
    val displayName: String,
    val email: String,
    val provider: MailProviderType,
    val authKind: AccountAuthKind,
    val brandColorHex: String,
    val unreadCount: Int = 0,
    val syncState: SyncHealthState = SyncHealthState.HEALTHY,
    val statusNote: String = "实时同步",
    val proxyMode: ProxyMode = ProxyMode.SYSTEM,
    val proxyRouteMode: AccountProxyRouteMode = AccountProxyRouteMode.FOLLOW_WORKSPACE,
    val signature: String = "发自 OmniMail Android · 本地加密工作空间"
)

@Serializable
enum class HandshakeStage { DNS, TLS, INBOUND_AUTH, OUTBOUND_SUBMISSION }

@Serializable
data class HandshakeStepResult(
    val stage: HandshakeStage,
    val title: String,
    val passed: Boolean,
    val latencyMs: Int,
    val detail: String,
    val suggestion: String = ""
)

@Serializable
data class ConnectionProbeReport(
    val email: String,
    val provider: MailProviderType,
    val allPassed: Boolean,
    val steps: List<HandshakeStepResult>,
    val failureActionHint: String = ""
)

@Serializable
data class OAuthAuthSession(
    val state: String,
    val authorizeUrl: String,
    val redirectUri: String,
    val provider: MailProviderType
)
