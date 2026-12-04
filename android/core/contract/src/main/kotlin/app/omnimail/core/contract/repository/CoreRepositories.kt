package app.omnimail.core.contract.repository

import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailFolderCounter
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.PreSendGuardResult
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
}

interface ComposeOutboxRepository {
    fun observeOutboxJobs(spaceId: String): Flow<List<OutboxJob>>
    fun inspectPreSendGuard(draft: ComposeDraft): PreSendGuardResult
    suspend fun saveDraft(draft: ComposeDraft)
    suspend fun enqueueSend(draft: ComposeDraft): OutboxJob
    suspend fun cancelUndoableOutboxJob(jobId: String): Boolean
    suspend fun retryFailedOutboxJob(jobId: String): OutboxJob?
}

interface SettingsSecurityRepository {
    fun observeSettings(): Flow<AppSettingsSnapshot>
    suspend fun updateThemeMode(mode: ThemeMode)
    suspend fun updateSettings(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot)
    suspend fun putEncryptedSecret(key: String, plainValue: String)
    suspend fun hasEncryptedSecret(key: String): Boolean
    suspend fun clearWorkspaceLocalCache(spaceId: String)
}
