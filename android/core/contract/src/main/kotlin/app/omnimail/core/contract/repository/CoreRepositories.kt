package app.omnimail.core.contract.repository

import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.DecryptedAttachmentPayload
import app.omnimail.core.contract.model.HistoryBackfillProgress
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailFolderCounter
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.OAuthAuthSession
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.PreSendGuardResult
import app.omnimail.core.contract.model.SanitizedRemoteImageBlob
import app.omnimail.core.contract.model.StagedAttachmentRef
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.model.WorkspaceProfile
import kotlinx.coroutines.flow.Flow

interface WorkspaceAccountRepository {
    fun observeWorkspaces(): Flow<List<WorkspaceProfile>>
    fun observeActiveWorkspaceId(): Flow<String>
    fun observeAccounts(spaceId: String): Flow<List<MailAccount>>
    fun getProviderPresets(): List<MailProviderPreset>
    suspend fun switchWorkspace(spaceId: String)
    suspend fun createWorkspace(name: String, isPrivateVault: Boolean): WorkspaceProfile
    suspend fun probeConnection(
        email: String,
        secretOrToken: String,
        provider: MailProviderType,
        imapHostOverride: String? = null,
        smtpHostOverride: String? = null
    ): ConnectionProbeReport
    suspend fun connectAccount(
        spaceId: String,
        displayName: String,
        email: String,
        secretOrToken: String,
        provider: MailProviderType
    ): MailAccount
    suspend fun repairAccountCredential(accountId: String, newSecret: String): Boolean
    suspend fun removeAccount(accountId: String)
    suspend fun startOAuthSession(provider: MailProviderType, clientId: String, loginHint: String = ""): OAuthAuthSession =
        throw UnsupportedOperationException("当前环境未启用 OAuth2 会话")
    suspend fun completeOAuthSession(spaceId: String, displayName: String, callbackUri: String): MailAccount =
        throw UnsupportedOperationException("当前环境未启用 OAuth2 回调")
    suspend fun getAccountProxySettings(accountId: String): AccountProxySettings = AccountProxySettings()
    suspend fun updateAccountProxySettings(accountId: String, settings: AccountProxySettings) = Unit
    suspend fun probeConnectionWithProxy(
        email: String,
        secretOrToken: String,
        provider: MailProviderType,
        imapHostOverride: String? = null,
        smtpHostOverride: String? = null,
        proxySettings: AccountProxySettings = AccountProxySettings()
    ): ConnectionProbeReport = probeConnection(email, secretOrToken, provider, imapHostOverride, smtpHostOverride)
    suspend fun connectAccountWithProxy(
        spaceId: String,
        displayName: String,
        email: String,
        secretOrToken: String,
        provider: MailProviderType,
        proxySettings: AccountProxySettings = AccountProxySettings()
    ): MailAccount = connectAccount(spaceId, displayName, email, secretOrToken, provider)
    suspend fun startOAuthSessionWithProxy(
        provider: MailProviderType,
        clientId: String,
        loginHint: String = "",
        proxySettings: AccountProxySettings = AccountProxySettings()
    ): OAuthAuthSession = startOAuthSession(provider, clientId, loginHint)
}

interface MailRepository {
    fun observeMessages(
        spaceId: String,
        accountId: String? = null,
        folder: SystemFolderKind = SystemFolderKind.INBOX,
        segment: MailFilterSegment = MailFilterSegment.ALL
    ): Flow<List<MailMessage>>
    fun observeMessageDetail(messageId: String): Flow<MailMessage?>
    fun observeFolderCounters(spaceId: String, accountId: String? = null): Flow<List<MailFolderCounter>>
    fun observeAttachments(spaceId: String): Flow<List<MailAttachment>>
    suspend fun searchMessages(query: MailSearchQuery): List<MailMessage>
    suspend fun toggleRead(messageIds: List<String>, markUnread: Boolean)
    suspend fun toggleStar(messageId: String)
    suspend fun archiveMessages(messageIds: List<String>)
    suspend fun snoozeMessages(messageIds: List<String>, untilLabel: String)
    suspend fun moveToTrash(messageIds: List<String>)
    suspend fun undoLastMailAction(messageIds: List<String>)
    suspend fun refreshSync(spaceId: String, accountId: String? = null): Int
    suspend fun ensureAttachmentCached(messageId: String, attachmentId: String): MailAttachment? = null
    suspend fun loadCachedAttachment(messageId: String, attachmentId: String): DecryptedAttachmentPayload? = null
    fun observeBackfillProgress(spaceId: String): Flow<HistoryBackfillProgress> =
        kotlinx.coroutines.flow.flowOf(HistoryBackfillProgress(spaceId = spaceId))
    suspend fun startHistoryBackfill(spaceId: String, accountId: String? = null) = Unit
    suspend fun setHistoryBackfillPaused(spaceId: String, paused: Boolean) = Unit
    suspend fun fetchSanitizedRemoteImage(messageId: String, imageUrl: String): SanitizedRemoteImageBlob? = null
    fun setForegroundPushActive(active: Boolean) = Unit
}

interface ComposeOutboxRepository {
    fun observeOutboxJobs(spaceId: String): Flow<List<OutboxJob>>
    fun inspectPreSendGuard(draft: ComposeDraft): PreSendGuardResult
    suspend fun saveDraft(draft: ComposeDraft)
    suspend fun enqueueSend(draft: ComposeDraft): OutboxJob
    suspend fun cancelUndoableOutboxJob(jobId: String): Boolean
    suspend fun retryFailedOutboxJob(jobId: String): OutboxJob?
    suspend fun stageAttachment(spaceId: String, fileName: String, mimeType: String, bytes: ByteArray): StagedAttachmentRef =
        StagedAttachmentRef("att-${fileName.hashCode()}", fileName, mimeType, bytes.size.toLong(), "${(bytes.size / 1024).coerceAtLeast(1)} KB")
}

interface SettingsSecurityRepository {
    fun observeSettings(): Flow<AppSettingsSnapshot>
    suspend fun updateThemeMode(mode: ThemeMode)
    suspend fun updateSettings(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot)
    suspend fun putEncryptedSecret(key: String, plainValue: String)
    suspend fun hasEncryptedSecret(key: String): Boolean
    suspend fun readConfigValue(key: String): String = ""
    suspend fun clearWorkspaceLocalCache(spaceId: String)
    suspend fun clearDemoSeedData(): Int = 0
    suspend fun buildSanitizedDiagnosticReport(versionName: String): String = "OmniMail Android v$versionName (0 PII)"
}
