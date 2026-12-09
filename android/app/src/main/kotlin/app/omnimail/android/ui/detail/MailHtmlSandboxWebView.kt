package app.omnimail.android.ui.detail

import android.annotation.SuppressLint
import android.content.Intent
import android.graphics.Color as AndroidColor
import android.net.Uri
import android.view.ViewGroup
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.browser.customtabs.CustomTabsIntent
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import app.omnimail.core.contract.model.SanitizedRemoteImageBlob
import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.data.protocol.HtmlMailSandboxSanitizer
import app.omnimail.core.designsystem.theme.OmniTheme
import java.io.ByteArrayInputStream
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking

/**
 * 画板 04.01：零脚本、CSP 强约束且外链图片强制走账户代理防 IP 泄漏的 HTML 邮件沙盒阅读器。
 */
@SuppressLint("SetJavaScriptEnabled")
@Composable
internal fun MailHtmlSandboxWebView(
    messageKey: String,
    sanitizedHtml: String,
    fallbackPlainText: String = "",
    allowRemoteImages: Boolean,
    securityLevel: SecurityBannerLevel,
    fetchProxiedImage: suspend (String) -> SanitizedRemoteImageBlob? = { null },
    onBlockedPhishingLink: () -> Unit
) {
    val context = LocalContext.current
    val isDark = OmniTheme.colors.isDark
    val effectiveAllowRemote = allowRemoteImages && securityLevel != SecurityBannerLevel.PHISHING_RISK
    val currentAllowRemote by rememberUpdatedState(effectiveAllowRemote)
    val currentImageFetcher by rememberUpdatedState(fetchProxiedImage)
    val initialEstimate = remember(messageKey, sanitizedHtml) {
        val visibleChars = sanitizedHtml.replace(Regex("<[^>]+>"), "").length
        val blocks = Regex("(?i)<(?:p|li|blockquote|tr|div|h[1-6])\\b").findAll(sanitizedHtml).count()
        (72 + (visibleChars / 26) * 24 + blocks * 22).coerceIn(140, 680)
    }
    var measuredHeightDp by remember(messageKey) { mutableIntStateOf(initialEstimate) }
    var isContentPainted by remember(messageKey) { mutableStateOf(false) }

    val fullDoc = remember(messageKey, sanitizedHtml, isDark, effectiveAllowRemote) {
        HtmlMailSandboxSanitizer.buildDocument(sanitizedHtml, isDark = isDark, allowRemoteImages = effectiveAllowRemote)
    }
    var lastLoadedDoc by remember { mutableStateOf("") }
    var retainedWebView by remember { mutableStateOf<WebView?>(null) }

    DisposableEffect(Unit) {
        onDispose {
            retainedWebView?.apply { stopLoading(); destroy() }
            retainedWebView = null
        }
    }

    fun syncContentHeight(view: WebView?) {
        val h = view?.contentHeight ?: 0
        if (h > 24) {
            val padded = (h + 12).coerceIn(96, 3200)
            if (kotlin.math.abs(padded - measuredHeightDp) >= 6) measuredHeightDp = padded
        }
    }

    if (!isContentPainted && fallbackPlainText.isNotBlank()) {
        androidx.compose.material3.Text(fallbackPlainText, style = OmniTheme.typography.bodyReading, color = OmniTheme.colors.textInk)
    }

    AndroidView(
        modifier = Modifier.fillMaxWidth().heightIn(
            min = if (isContentPainted) measuredHeightDp.dp else 1.dp,
            max = if (isContentPainted) 3200.dp else 2.dp
        ),
        factory = { ctx ->
            object : WebView(ctx) {
                override fun onSizeChanged(w: Int, h: Int, ow: Int, oh: Int) {
                    super.onSizeChanged(w, h, ow, oh)
                    post { syncContentHeight(this) }
                }
            }.apply {
                layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT)
                setBackgroundColor(AndroidColor.TRANSPARENT)
                isVerticalScrollBarEnabled = false
                isHorizontalScrollBarEnabled = false
                viewTreeObserver.addOnPreDrawListener { syncContentHeight(this); true }
                settings.apply {
                    javaScriptEnabled = false; allowFileAccess = false; allowContentAccess = false
                    @Suppress("DEPRECATION")
                    databaseEnabled = false
                    domStorageEnabled = false
                    @Suppress("DEPRECATION")
                    saveFormData = false
                    setSupportZoom(false)
                    blockNetworkLoads = !effectiveAllowRemote
                    blockNetworkImage = !effectiveAllowRemote
                }
                webViewClient = object : WebViewClient() {
                    override fun shouldInterceptRequest(view: WebView?, request: WebResourceRequest?): WebResourceResponse? {
                        val uri = request?.url ?: return blockedResponse()
                        val scheme = uri.scheme?.lowercase().orEmpty()
                        if (scheme == "about" || scheme == "data") return null
                        if (!currentAllowRemote || scheme != "https" || request.isForMainFrame) return blockedResponse()
                        val blob = runCatching {
                            runBlocking(Dispatchers.IO) { currentImageFetcher(uri.toString()) }
                        }.getOrNull() ?: return blockedResponse()
                        return WebResourceResponse(
                            blob.mimeType, null, 200, "OK",
                            mapOf("Cache-Control" to "no-store", "X-Content-Type-Options" to "nosniff"),
                            ByteArrayInputStream(blob.bytes)
                        )
                    }

                    override fun onPageCommitVisible(view: WebView?, url: String?) {
                        isContentPainted = true; syncContentHeight(view)
                    }

                    override fun onPageFinished(view: WebView?, url: String?) {
                        isContentPainted = true; syncContentHeight(view)
                        view?.postDelayed({ syncContentHeight(view) }, 80L)
                        view?.postDelayed({ syncContentHeight(view) }, 240L)
                    }

                    override fun shouldOverrideUrlLoading(view: WebView?, request: WebResourceRequest?): Boolean {
                        val uri: Uri = request?.url ?: return true
                        val scheme = uri.scheme?.lowercase().orEmpty()
                        if (scheme != "https" && scheme != "http") return true
                        if (securityLevel == SecurityBannerLevel.PHISHING_RISK) {
                            onBlockedPhishingLink(); return true
                        }
                        runCatching { CustomTabsIntent.Builder().setShowTitle(true).build().launchUrl(context, uri) }
                            .onFailure { runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, uri).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } }
                        return true
                    }
                }
                retainedWebView = this
            }
        },
        update = { webView ->
            webView.settings.blockNetworkLoads = !effectiveAllowRemote
            webView.settings.blockNetworkImage = !effectiveAllowRemote
            if (lastLoadedDoc != fullDoc) {
                lastLoadedDoc = fullDoc
                webView.loadDataWithBaseURL("about:blank", fullDoc, "text/html", "utf-8", null)
            }
        }
    )
}

private fun blockedResponse(): WebResourceResponse =
    WebResourceResponse("text/plain", "utf-8", 403, "Blocked", mapOf("Cache-Control" to "no-store"), ByteArrayInputStream(ByteArray(0)))
