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
 * 3. 解析系统 `Intent.ACTION_SEND` 与 `mailto:` 外部唤起直达写信页（画板 10.03）。
 */
class MainActivity : FragmentActivity() {

    private val appContainer by lazy { OmniAppContainer.fromContext(applicationContext) }
    private var pendingComposeRoute by mutableStateOf<OmniScreenRoute.Compose?>(null)

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) {
            pendingComposeRoute = parseExternalComposeIntent(intent)
        }

        setContent {
            CompositionLocalProvider(LocalOmniContainer provides appContainer) {
                OmniMailAppRoot(
                    container = appContainer,
                    externalComposeRoute = pendingComposeRoute,
                    onConsumeExternalCompose = { pendingComposeRoute = null }
                )
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        parseExternalComposeIntent(intent)?.let { pendingComposeRoute = it }
    }

    companion object {
        internal fun parseExternalComposeIntent(intent: Intent?): OmniScreenRoute.Compose? {
            if (intent == null) return null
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
