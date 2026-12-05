package app.omnimail.android

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.fragment.app.FragmentActivity
import app.omnimail.android.di.LocalOmniContainer
import app.omnimail.android.di.OmniAppContainer
import app.omnimail.android.ui.OmniMailAppRoot
import app.omnimail.android.ui.navigation.OmniScreenRoute

/**
 * OmniMail Android 宿主 Activity：
 * 1. 继承 [FragmentActivity] 以承载原生 `BiometricPrompt` 硬件级生物识别；
 * 2. 启用 Android 15 Edge-to-Edge 状态栏与手势导航栏沉浸避让；
 * 3. 解析系统 `Intent.ACTION_SEND`、`mailto:` 与 OAuth2 PKCE `oauth2redirect` 回调。
 */
class MainActivity : FragmentActivity() {

    private val appContainer by lazy { OmniAppContainer.fromContext(applicationContext) }
    private var pendingComposeRoute by mutableStateOf<OmniScreenRoute.Compose?>(null)
    private var pendingOAuthCallbackUri by mutableStateOf<String?>(null)
    private var pendingOpenMessageId by mutableStateOf<String?>(null)

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) {
            pendingComposeRoute = parseExternalComposeIntent(intent)
            pendingOAuthCallbackUri = parseOAuthRedirectIntent(intent)
            pendingOpenMessageId = parseExternalMessageId(intent)
        }

        setContent {
            CompositionLocalProvider(LocalOmniContainer provides appContainer) {
                OmniMailAppRoot(
                    container = appContainer,
                    externalComposeRoute = pendingComposeRoute,
                    onConsumeExternalCompose = { pendingComposeRoute = null },
                    externalOAuthCallback = pendingOAuthCallbackUri,
                    onConsumeOAuthCallback = { pendingOAuthCallbackUri = null },
                    externalOpenMessageId = pendingOpenMessageId,
                    onConsumeOpenMessage = { pendingOpenMessageId = null }
                )
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        parseExternalComposeIntent(intent)?.let { pendingComposeRoute = it }
        parseOAuthRedirectIntent(intent)?.let { pendingOAuthCallbackUri = it }
        parseExternalMessageId(intent)?.let { pendingOpenMessageId = it }
    }

    companion object {
        const val EXTRA_OPEN_MESSAGE_ID = "app.omnimail.android.OPEN_MESSAGE_ID"
        const val EXTRA_OPEN_COMPOSE = "app.omnimail.android.OPEN_COMPOSE"

        internal fun parseExternalMessageId(intent: Intent?): String? =
            intent?.getStringExtra(EXTRA_OPEN_MESSAGE_ID)?.trim()?.take(128)?.takeIf { it.isNotEmpty() }

        internal fun parseOAuthRedirectIntent(intent: Intent?): String? {
            if (intent?.action != Intent.ACTION_VIEW) return null
            val uri = intent.data ?: return null
            if (!uri.scheme.equals("app.omnimail.android", ignoreCase = true)) return null
            val validTarget = uri.host.equals("oauth2redirect", ignoreCase = true) ||
                uri.path.equals("/oauth2redirect", ignoreCase = true)
            if (!validTarget) return null
            return uri.toString().takeIf { "code=" in it || "error=" in it }
        }

        internal fun parseExternalComposeIntent(intent: Intent?): OmniScreenRoute.Compose? {
            if (intent == null) return null
            if (intent.getBooleanExtra(EXTRA_OPEN_COMPOSE, false)) return OmniScreenRoute.Compose()
            return when (intent.action) {
                Intent.ACTION_SEND -> {
                    val subject = intent.getStringExtra(Intent.EXTRA_SUBJECT)?.take(200).orEmpty()
                    val text = intent.getStringExtra(Intent.EXTRA_TEXT)?.take(4000).orEmpty()
                    val emails = intent.getStringArrayExtra(Intent.EXTRA_EMAIL)
                        ?.joinToString(", ") { it.trim().take(120) }
                        .orEmpty()
                    OmniScreenRoute.Compose(initialTo = emails, initialSubject = subject, initialBody = text)
                }
                Intent.ACTION_SENDTO, Intent.ACTION_VIEW -> {
                    val uri: Uri = intent.data ?: return null
                    if (!uri.scheme.equals("mailto", ignoreCase = true)) return null
                    val raw = uri.schemeSpecificPart.orEmpty()
                    val recipient = raw.substringBefore("?").trim().take(180)
                    val subject = uri.getQueryParameter("subject")?.take(200).orEmpty()
                    val body = uri.getQueryParameter("body")?.take(4000).orEmpty()
                    OmniScreenRoute.Compose(initialTo = recipient, initialSubject = subject, initialBody = body)
                }
                else -> null
            }
        }
    }
}
