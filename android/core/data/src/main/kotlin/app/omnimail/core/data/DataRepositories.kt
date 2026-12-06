package app.omnimail.core.data

import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.data.db.CATALOG
import app.omnimail.core.data.db.RecordKind.WORKSPACE
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.KeylessTranslationClient
import app.omnimail.core.data.network.OAuthPkceAndHttpsClient
import app.omnimail.core.data.network.OpenAiGatewayClient
import app.omnimail.core.data.network.ProxyRouteResolver
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.repository.*
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.service.*
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

internal class DataRepositories(
    store: RecordStore,
    settings: SettingsStorage,
    vault: CredentialVault,
    probe: ConnectionProbeService,
    now: () -> Long = System::currentTimeMillis,
    attachmentStore: AttachmentBlobStorage = InMemoryAttachmentStore(),
    bgScope: CoroutineScope? = null,
    backfillTransport: BackfillTransport = LiveBackfillTransport()
) : OmniMailRepositoryBundle {
    constructor(
        store: RecordStore,
        settings: SettingsStorage,
        vault: CredentialVault,
        probe: ConnectionProbeService,
        now: () -> Long
    ) : this(store, settings, vault, probe, now, InMemoryAttachmentStore())

    private val identity = ReplyIdentity()
    private val network = HttpClientFactory.publicGateway()
    private val oauth = OAuthPkceAndHttpsClient(network)
    override val settingsSecurity = SettingsDataRepository(store, settings, vault, identity, attachmentStore)
    internal val routeResolver = ProxyRouteResolver(store, vault, settingsSecurity)
    private val channels = MailChannels(store, vault, attachmentStore, oauth, routeResolver::resolveForAccount) { space, newMessages ->
        val ws = store.read(CATALOG) { get<WorkspaceProfile>(WORKSPACE, space) }
        OmniMailDataModule.notifyIngested(space, ws, settingsSecurity.snapshot(), newMessages)
    }
    private val inboundAttachments = InboundAttachmentService(
        store, attachmentStore, channels::resolveActiveSecret, resolveRoute = routeResolver::resolveForAccount
    )
    internal val backfillCoordinator = HistoryBackfillCoordinator(
        store, settingsSecurity, channels::resolveActiveSecret, backfillTransport, bgScope,
        resolveRoute = routeResolver::resolveForAccount
    )
    internal val idleManager: ForegroundImapIdleManager? = bgScope?.let { scope ->
        ForegroundImapIdleManager(
            store = store,
            settings = settingsSecurity,
            resolveSecret = channels::resolveActiveSecret,
            resolveRoute = routeResolver::resolveForAccount,
            onMailArrivedSync = { space, accId -> channels.refresh(space, accId, settingsSecurity.snapshot().syncWindowDays) },
            scope = scope
        ).also { it.startWatching() }
    }
    override val workspaceAccounts = WorkspaceRepository(store, vault, probe, identity, settingsSecurity, oauth, routeResolver) { space, accountId ->
        val syncDays = settingsSecurity.snapshot().syncWindowDays
        if (bgScope != null) bgScope.launch { channels.refresh(space, accountId, syncDays) }
        else channels.refresh(space, accountId, syncDays)
    }
    override val mail = MailDataRepository(
        store, settingsSecurity, identity, inboundAttachments, backfillCoordinator,
        routeResolver::resolveForAccount, idleManager
    ) { space, account ->
        channels.refresh(space, account, settingsSecurity.snapshot().syncWindowDays)
    }
    override val composeOutbox = ComposeOutboxDataRepository(store, settingsSecurity, identity, now, attachmentStore)
    override val peopleContacts = PeopleDataRepository(store, composeOutbox, settingsSecurity, backfillCoordinator::backfillContact)
    override val calendarRules = CalendarDataRepository(store)
    override val aiAssistant = AiDataRepository(
        store, vault, settingsSecurity, OpenAiGatewayClient(network), KeylessTranslationClient(network)
    )
    val dispatcher = OutboxDispatcher(store, channels, now)
}
